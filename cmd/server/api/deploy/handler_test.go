// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package deploy

import (
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/zhenorzz/goploy/config"
	"github.com/zhenorzz/goploy/database"
	"github.com/zhenorzz/goploy/internal/model"
	"github.com/zhenorzz/goploy/internal/server"
	"github.com/zhenorzz/goploy/internal/server/response"
	_ "modernc.org/sqlite"
)

func TestCallbackHandlerRejectsInvalidSignatures(t *testing.T) {
	origKey := config.Toml.JWT.Key
	defer func() { config.Toml.JWT.Key = origKey }()
	config.Toml.JWT.Key = "test-signing-key-32-bytes-minimum"

	futureExp := time.Now().Add(time.Hour).Unix()
	futureExpStr := strconv.FormatInt(futureExp, 10)
	validSignForID1 := signReviewCallback(1, futureExp)

	pastExp := time.Now().Add(-time.Hour).Unix()
	pastExpStr := strconv.FormatInt(pastExp, 10)
	pastSign := signReviewCallback(1, pastExp)

	tests := []struct {
		name  string
		query url.Values
	}{
		{
			name:  "missing sign and expires",
			query: url.Values{"project_review_id": {"1"}},
		},
		{
			name:  "missing sign",
			query: url.Values{"project_review_id": {"1"}, "expires": {futureExpStr}},
		},
		{
			name:  "forged sign",
			query: url.Values{"project_review_id": {"1"}, "expires": {futureExpStr}, "sign": {strings.Repeat("a", 64)}},
		},
		{
			name:  "tampered review id",
			query: url.Values{"project_review_id": {"2"}, "expires": {futureExpStr}, "sign": {validSignForID1}},
		},
		{
			name:  "tampered expires",
			query: url.Values{"project_review_id": {"1"}, "expires": {strconv.FormatInt(futureExp+1, 10)}, "sign": {validSignForID1}},
		},
		{
			name:  "expired valid sign",
			query: url.Values{"project_review_id": {"1"}, "expires": {pastExpStr}, "sign": {pastSign}},
		},
	}

	d := Deploy{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gp := &server.Goploy{URLQuery: tc.query}
			resp := d.Callback(gp)
			jsonResp, ok := resp.(response.JSON)
			if !ok {
				t.Fatalf("expected response.JSON, got %T", resp)
			}
			if jsonResp.Code != response.Deny {
				t.Fatalf("expected response.Deny (%d), got %d (%s)", response.Deny, jsonResp.Code, jsonResp.Message)
			}
		})
	}
}

func setupWebhookTestDB(t *testing.T) {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "goploy.db")
	runner, err := model.Open(config.DBConfig{
		Type:     "sqlite",
		Database: dbPath,
	})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := runner.CreateDB(dbPath); err != nil {
		_ = runner.Close()
		t.Fatalf("create db failed: %v", err)
	}
	if err := runner.UseDB(dbPath); err != nil {
		_ = runner.Close()
		t.Fatalf("use db failed: %v", err)
	}
	if err := runner.ImportSQL(database.GoploySQL); err != nil {
		_ = runner.Close()
		t.Fatalf("import sqlite goploy.sql failed: %v", err)
	}

	prevDB := model.DB
	model.DB = runner
	t.Cleanup(func() {
		model.DB = prevDB
		_ = runner.Close()
	})
}

func TestWebhookHandlerProjectState(t *testing.T) {
	setupWebhookTestDB(t)

	projID, err := (model.Project{
		NamespaceID: 1,
		Name:        "webhook-demo",
		RepoType:    model.RepoGit,
		URL:         "https://example.com/demo.git",
		Path:        "/var/www/demo",
		Branch:      "feat/webhook",
	}).AddRow()
	if err != nil {
		t.Fatalf("Project.AddRow failed: %v", err)
	}

	d := Deploy{}
	projIDStr := strconv.FormatInt(projID, 10)

	// 1. Enabled project with valid ref should succeed.
	resp := d.Webhook(&server.Goploy{
		URLQuery: url.Values{"project_id": {projIDStr}},
		Body:     []byte(`{"ref":"refs/heads/feat/webhook"}`),
	})
	jsonResp, ok := resp.(response.JSON)
	if !ok {
		t.Fatalf("expected response.JSON, got %T", resp)
	}
	if jsonResp.Code != response.Pass || jsonResp.Message != "receive push signal" {
		t.Fatalf("expected Pass/'receive push signal', got code=%d message=%q", jsonResp.Code, jsonResp.Message)
	}

	updated, err := (model.Project{ID: projID}).GetData()
	if err != nil {
		t.Fatalf("Project.GetData failed: %v", err)
	}
	if updated.DeployState != model.ProjectDeploying || updated.LastPublishToken == "" {
		t.Fatalf("expected DeployState=ProjectDeploying and non-empty LastPublishToken, got state=%d token=%q", updated.DeployState, updated.LastPublishToken)
	}

	// 2. Disabled project should be rejected with Deny.
	if err := (model.Project{ID: projID}).RemoveRow(); err != nil {
		t.Fatalf("Project.RemoveRow failed: %v", err)
	}
	resp = d.Webhook(&server.Goploy{
		URLQuery: url.Values{"project_id": {projIDStr}},
		Body:     []byte(`{"ref":"refs/heads/feat/webhook"}`),
	})
	jsonResp, ok = resp.(response.JSON)
	if !ok {
		t.Fatalf("expected response.JSON, got %T", resp)
	}
	if jsonResp.Code != response.Deny || jsonResp.Message != "Project is disabled" {
		t.Fatalf("expected Deny/'Project is disabled', got code=%d message=%q", jsonResp.Code, jsonResp.Message)
	}
}
