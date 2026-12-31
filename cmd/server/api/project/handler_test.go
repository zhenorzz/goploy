// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package project

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/zhenorzz/goploy/config"
	"github.com/zhenorzz/goploy/database"
	"github.com/zhenorzz/goploy/internal/model"
	"github.com/zhenorzz/goploy/internal/server"
	"github.com/zhenorzz/goploy/internal/server/response"
	_ "modernc.org/sqlite"
)

func TestEditAfterPullWithStaleProjectUser(t *testing.T) {
	db, err := model.Open(config.DBConfig{Type: "sqlite", Database: filepath.Join(t.TempDir(), "goploy.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	prev := model.DB
	model.DB = db
	defer func() { model.DB = prev }()
	if err := db.ImportSQL(database.GoploySQL); err != nil {
		t.Fatal(err)
	}
	// User 2 left namespace 1 before project bindings were cleaned up.
	_, err = db.Exec(`
		INSERT INTO user (id, name) VALUES (2, 'former member');
		INSERT INTO namespace_user (namespace_id, user_id) VALUES (2, 2);
		INSERT INTO project (id, namespace_id, repo_type, script) VALUES (1, 1, 'empty', '{}');
		INSERT INTO project_user (project_id, user_id) VALUES (1, 1), (1, 2);
	`)
	if err != nil {
		t.Fatal(err)
	}

	// A stale binding must not exempt an explicitly submitted non-member.
	gp := &server.Goploy{Body: []byte(`{"id":1,"repoType":"empty","userIds":[1,2],
		"script":{"afterPull":{"mode":"bash","content":"echo rejected"}}}`)}
	gp.Namespace.ID = 1
	gp.UserInfo.ID = 1
	res := (Project{}).Edit(gp).(response.JSON)
	if res.Code != response.Deny || res.Message != "no permission to bind user" {
		t.Fatalf("expected non-member binding to be denied, got %+v", res)
	}

	// The editor submits the IDs returned by the binding list.
	users, err := (model.ProjectUser{ProjectID: 1}).GetBindUserListByProjectID()
	if err != nil || len(users) != 1 || users[0].UserID != 1 {
		t.Fatalf("expected only the current member, got %v (err=%v)", users, err)
	}
	gp.Body = []byte(fmt.Sprintf(`{"id":1,"repoType":"empty","userIds":[%d],
		"script":{"afterPull":{"mode":"bash","content":"echo updated"}}}`, users[0].UserID))
	res = (Project{}).Edit(gp).(response.JSON)
	if res.Code != response.Pass {
		t.Fatalf("edit using current members failed: %+v", res)
	}
	var stale bool
	err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM project_user WHERE project_id = 1 AND user_id = 2)").Scan(&stale)
	if err != nil || stale {
		t.Fatalf("expected stale binding to be removed, got bound=%v (err=%v)", stale, err)
	}
	saved, err := (model.Project{ID: 1, NamespaceID: 1, UserID: 1}).GetUserProjectData()
	if err != nil || saved.Script.AfterPull.Content != "echo updated" {
		t.Fatalf("stored script = %q (err=%v)", saved.Script.AfterPull.Content, err)
	}
}
