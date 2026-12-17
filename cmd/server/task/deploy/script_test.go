// Copyright 2026 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package deploy

import (
	"testing"

	"github.com/zhenorzz/goploy/internal/model"
	"github.com/zhenorzz/goploy/internal/repo"
)

func TestRenderAfterDeployScriptVariables(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef01234567"
	const fields = "${COMMIT_ID} ${COMMIT_SHORT_ID} ${COMMIT_TAG} ${COMMIT_BRANCH} ${COMMIT_TIMESTAMP} ${COMMIT_AUTHOR} ${COMMIT_MESSAGE}"
	info := repo.CommitInfo{
		Commit:    id,
		Tag:       "v1.0",
		Branch:    "origin/demo",
		Timestamp: 1700000000,
		Author:    "Alice",
		Message:   "Fix typo",
	}
	project := model.Project{Branch: "main"}
	project.Script.AfterDeploy.Content = "${PROJECT_BRANCH} " + fields

	want := id + " 012345 v1.0 origin/demo 1700000000 Alice Fix typo"
	if got := RenderAfterDeployScript(project, info, model.ProjectServer{}, 1, 0); got != "main "+want {
		t.Fatalf("remote script = %q", got)
	}
	if got := info.ReplaceVars(fields); got != want {
		t.Errorf("local script = %q", got)
	}
}

func TestRenderAfterDeployScriptCompatibility(t *testing.T) {
	server := model.ProjectServer{Server: model.Server{Name: "worker", OS: model.ServerOSWindows}}
	project := model.Project{Branch: "release/$VERSION"}
	info := repo.CommitInfo{
		Commit:  "abcdef123456",
		Tag:     "v1+${COMMIT_ID}",
		Branch:  "origin/feature/test(1)",
		Author:  "Alice",
		Message: "merge ${COMMIT_BRANCH}",
	}
	script := &project.Script.AfterDeploy

	// Special characters work consistently across all platforms (including Windows) without double-expanding commit vars.
	script.Content = "echo ${PROJECT_BRANCH} ${COMMIT_BRANCH} ${COMMIT_TAG} ${COMMIT_MESSAGE}"
	wantSpecial := "echo release/$VERSION origin/feature/test(1) v1+${COMMIT_ID} merge ${COMMIT_BRANCH}"
	if got := RenderAfterDeployScript(project, info, server, 2, 1); got != wantSpecial {
		t.Fatalf("special chars script = %q", got)
	}

	// Custom variables take precedence over newly added commit placeholders, and their values are not re-expanded.
	project.Script.CustomVariables = []model.ProjectScriptCustomVariable{
		{Name: "COMMIT_TAG", Value: "custom"},
		{Name: "MODE", Value: "${COMMIT_ID}"},
	}
	script.Content = "echo ${SERVER_NAME} ${SERVER_SERIAL_NUMBER}/${SERVER_TOTAL_NUMBER} ${COMMIT_TAG} ${MODE} ${HOME}"
	if got := RenderAfterDeployScript(project, info, server, 2, 1); got != "echo worker 1/2 custom ${COMMIT_ID} ${HOME}" {
		t.Fatalf("legacy script = %q", got)
	}

	// Non-Git repositories with short or empty commit IDs.
	project.Script.CustomVariables = nil
	script.Content = "${COMMIT_ID}:${COMMIT_SHORT_ID}:${COMMIT_TAG}"
	for _, id := range []string{"r42", ""} {
		got := RenderAfterDeployScript(project, repo.CommitInfo{Commit: id, Branch: "topic/$x"}, server, 2, 1)
		if got != id+":"+id+":" {
			t.Errorf("non-Git commit %q rendered as %q", id, got)
		}
	}
}
