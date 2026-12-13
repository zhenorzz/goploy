// Copyright 2026 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package deploy

import (
	"encoding/json"
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/zhenorzz/goploy/internal/model"
	"github.com/zhenorzz/goploy/internal/repo"
)

func TestAfterDeployVariables(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef01234567"
	const fields = "${COMMIT_ID} ${COMMIT_SHORT_ID} ${COMMIT_TAG} ${COMMIT_BRANCH} ${COMMIT_TIMESTAMP}"
	const freeText = "${COMMIT_AUTHOR} ${COMMIT_MESSAGE}"
	info := repo.CommitInfo{Commit: id, Tag: "v1.0", Branch: "origin/demo", Timestamp: 1700000000, Author: "Alice", Message: "Fix typo"}
	task := Gsync{Project: model.Project{Branch: "main"}, CommitInfo: info}
	task.Project.Script.AfterDeploy.Content = "${PROJECT_BRANCH} " + fields + " " + freeText
	got, _, err := task.afterDeployScript(model.ProjectServer{}, 0)
	want := id + " 012345 v1.0 origin/demo 1700000000"
	if err != nil || got != "main "+want+" "+freeText {
		t.Fatalf("remote script = %q, err = %v", got, err)
	}
	if got := info.ReplaceVars(fields + " " + freeText); got != want+" Alice Fix typo" {
		t.Errorf("local script = %q", got)
	}
}

func TestAfterDeployCompatibility(t *testing.T) {
	server := model.ProjectServer{Server: model.Server{Name: "worker", OS: model.ServerOSWindows}}
	task := Gsync{ProjectServers: model.ProjectServers{server, {}}, CommitInfo: repo.CommitInfo{Tag: "v1+$x"}}
	script := &task.Project.Script.AfterDeploy
	script.Content = "echo ${SERVER_NAME} ${SERVER_SERIAL_NUMBER}/${SERVER_TOTAL_NUMBER} ${COMMIT_TAG} ${MODE} ${HOME}"
	if _, _, err := task.afterDeployScript(server, 1); err == nil {
		t.Fatal("Windows defaults to cmd, which cannot use shell bindings")
	}
	task.Project.Script.CustomVariables = []model.ProjectScriptCustomVariable{
		{Name: "COMMIT_TAG", Value: "custom"}, {Name: "MODE", Value: "${COMMIT_ID}"},
	}
	if got, _, err := task.afterDeployScript(server, 1); err != nil || got != "echo worker 1/2 custom ${COMMIT_ID} ${HOME}" {
		t.Fatalf("legacy script = %q, err = %v", got, err)
	}

	task.Project.Branch = "release/$VERSION"
	script.Content = "echo ${PROJECT_BRANCH} ${COMMIT_TAG}"
	if got, _, err := task.afterDeployScript(model.ProjectServer{}, 0); err != nil || got != "echo release/$VERSION custom" {
		t.Fatalf("legacy shell script = %q, err = %v", got, err)
	}

	task.Project.Script.CustomVariables = nil
	script.Content = "${COMMIT_ID}:${COMMIT_SHORT_ID}:${COMMIT_TAG}"
	for _, id := range []string{"r42", ""} {
		task.CommitInfo = repo.CommitInfo{Commit: id, Branch: "topic/$x"}
		if got, _, err := task.afterDeployScript(server, 1); err != nil || got != id+":"+id+":" {
			t.Errorf("non-Git commit %q rendered as %q, err = %v", id, got, err)
		}
	}
}

func TestAfterDeployShellRefs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires /bin/sh")
	}
	info := repo.CommitInfo{Branch: "topic/it's-$HOME", Tag: "v1+\"${COMMIT_ID}$USER;"}
	task := Gsync{CommitInfo: info, Project: model.Project{Branch: "main/$HOME"}}
	const command = `printf '%s|%s|%s' "${COMMIT_BRANCH}" 'tag=${COMMIT_TAG}' "${PROJECT_BRANCH}"`
	check := func(script string) {
		t.Helper()
		cmd := exec.Command("/bin/sh", "-c", script)
		cmd.Dir = t.TempDir()
		if out, err := cmd.CombinedOutput(); err != nil || string(out) != info.Branch+"|tag="+info.Tag+"|main/$HOME" {
			t.Errorf("output = %q, err = %v", out, err)
		}
	}
	script := &task.Project.Script.AfterDeploy
	script.Content = command
	content, _, err := task.afterDeployScript(model.ProjectServer{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	check(content)

	script.Mode = "yaml"
	script.Content = "steps:\n" + strings.Repeat("  - name: release-${COMMIT_TAG}\n    commands:\n      - "+command+"\n", 2)
	_, pipeline, err := task.afterDeployScript(model.ProjectServer{}, 0)
	if err != nil || len(pipeline.Steps) != 2 {
		t.Fatalf("pipeline = %+v, err = %v", pipeline, err)
	}
	for _, step := range pipeline.Steps {
		if step.Name != "release-"+info.Tag {
			t.Errorf("unexpected step name %q", step.Name)
		}
		check(strings.Join(step.Commands, "\n"))
	}
}

func TestAfterDeployShellEdgeCases(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires /bin/sh")
	}

	t.Run("comments with apostrophes and shebang", func(t *testing.T) {
		info := repo.CommitInfo{Tag: "v1.0 a b", Branch: "feat/it's-$HOME"}
		task := Gsync{CommitInfo: info}
		task.Project.Script.AfterDeploy.Mode = "bash"
		task.Project.Script.AfterDeploy.Content = strings.Join([]string{
			"#!/usr/bin/env bash",
			"# don't skip check",
			`printf '<%s>|<%s>\n' "${COMMIT_TAG}" "${COMMIT_BRANCH}"`,
			"echo 'ok'",
			"# it's done",
		}, "\n")

		content, _, err := task.afterDeployScript(model.ProjectServer{}, 0)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(content, "#!/usr/bin/env bash\n") {
			t.Fatalf("shebang displaced: %q", content)
		}
		cmd := exec.Command("/bin/bash", "-c", content)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("bash failed: %v, output=%q, script=%q", err, out, content)
		}
		want := "<v1.0 a b>|<feat/it's-$HOME>\nok\n"
		if string(out) != want {
			t.Errorf("output = %q, want %q (script=%q)", string(out), want, content)
		}
	})

	t.Run("heredoc with apostrophes and here-string", func(t *testing.T) {
		info := repo.CommitInfo{Tag: "v1.0 $USER"}
		task := Gsync{CommitInfo: info}
		task.Project.Script.AfterDeploy.Mode = "bash"
		task.Project.Script.AfterDeploy.Content = strings.Join([]string{
			"cat <<EOF",
			"don't break ${COMMIT_TAG}",
			"it's fine",
			"EOF",
			"cat <<< 'tag=${COMMIT_TAG}'",
			"printf '%s' $'ansi=${COMMIT_TAG}\\n'",
		}, "\n")

		content, _, err := task.afterDeployScript(model.ProjectServer{}, 0)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("/bin/bash", "-c", content)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("bash failed: %v, output=%q, script=%q", err, out, content)
		}
		want := "don't break v1.0 $USER\nit's fine\ntag=v1.0 $USER\nansi=v1.0 $USER\n"
		if string(out) != want {
			t.Errorf("output = %q, want %q (script=%q)", string(out), want, content)
		}
	})

	t.Run("yaml scoped tag starting with at sign", func(t *testing.T) {
		task := Gsync{CommitInfo: repo.CommitInfo{Tag: "@scope/pkg@1.0.0"}}
		task.Project.Script.AfterDeploy.Mode = "yaml"
		task.Project.Script.AfterDeploy.Content = "steps:\n  - name: ${COMMIT_TAG}\n    image: alpine:latest\n    commands:\n      - printf '%s' \"${COMMIT_TAG}\"\n"

		_, pipeline, err := task.afterDeployScript(model.ProjectServer{}, 0)
		if err != nil || len(pipeline.Steps) != 1 {
			t.Fatalf("pipeline = %+v, err = %v", pipeline, err)
		}
		if pipeline.Steps[0].Name != "@scope/pkg@1.0.0" {
			t.Errorf("step name = %q, want %q", pipeline.Steps[0].Name, "@scope/pkg@1.0.0")
		}
		cmd := exec.Command("/bin/sh", "-c", strings.Join(pipeline.Steps[0].Commands, "\n"))
		out, err := cmd.CombinedOutput()
		if err != nil || string(out) != "@scope/pkg@1.0.0" {
			t.Errorf("output = %q, err = %v", out, err)
		}
	})
}

func TestSetAfterDeployErrorTrace(t *testing.T) {
	trace := model.PublishTrace{
		Type: model.Deploy,
		Ext:  `{"branch":"origin/dev","commit":"abc"}`,
	}
	server := model.ProjectServer{
		ServerID: 7,
		Server:   model.Server{Name: "verify-win"},
	}
	setAfterDeployErrorTrace(&trace, server, "echo ${COMMIT_TAG}", errors.New("cannot safely substitute ${COMMIT_TAG} in cmd mode"))

	if trace.Type != model.AfterDeploy {
		t.Errorf("Type = %d, want %d", trace.Type, model.AfterDeploy)
	}
	if trace.State != model.Fail {
		t.Errorf("State = %d, want %d", trace.State, model.Fail)
	}
	if trace.Detail != "cannot safely substitute ${COMMIT_TAG} in cmd mode" {
		t.Errorf("Detail = %q", trace.Detail)
	}
	var ext struct {
		ServerID   int64  `json:"serverId"`
		ServerName string `json:"serverName"`
		Script     string `json:"script"`
	}
	if err := json.Unmarshal([]byte(trace.Ext), &ext); err != nil {
		t.Fatalf("invalid Ext JSON %q: %v", trace.Ext, err)
	}
	if ext.ServerID != 7 || ext.ServerName != "verify-win" || ext.Script != "echo ${COMMIT_TAG}" {
		t.Errorf("unexpected Ext = %+v", ext)
	}
}
