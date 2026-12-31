package model

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhenorzz/goploy/config"
	"github.com/zhenorzz/goploy/database"

	_ "modernc.org/sqlite"
)

func setupSQLiteTestDB(t *testing.T) *SQLRunner {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "nested", "goploy.db")
	runner, err := Open(config.DBConfig{
		Type:     "sqlite",
		Database: dbPath,
	})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := runner.CreateDB(dbPath); err != nil {
		t.Fatalf("create db failed: %v", err)
	}
	if err := runner.UseDB(dbPath); err != nil {
		t.Fatalf("use db failed: %v", err)
	}
	if err := runner.ImportSQL(database.GoploySQL); err != nil {
		t.Fatalf("import sqlite goploy.sql failed: %v", err)
	}

	prevDB := DB
	DB = runner
	t.Cleanup(func() {
		DB = prevDB
		_ = runner.Close()
	})
	return runner
}

func TestSQLiteInitAndUpdate(t *testing.T) {
	setupSQLiteTestDB(t)

	// Re-importing goploy.sql should be idempotent.
	if err := DB.ImportSQL(database.GoploySQL); err != nil {
		t.Fatalf("idempotent import failed: %v", err)
	}

	sc, err := (SystemConfig{Key: "version"}).GetDataByKey()
	if err != nil {
		t.Fatalf("get version failed: %v", err)
	}
	if sc.Value == "" {
		t.Fatal("expected non-empty system_config version")
	}

	// Update to current version should be a no-op.
	if err := Update(sc.Value); err != nil {
		t.Fatalf("update to current version failed: %v", err)
	}

	// Verify seed admin user and permissions.
	admin, err := (User{Account: "admin"}).GetDataByAccount()
	if err != nil {
		t.Fatalf("get admin failed: %v", err)
	}
	if admin.ID != 1 || admin.SuperManager != SuperManager {
		t.Fatalf("unexpected admin user: %+v", admin)
	}

	permIDs, err := (Permission{}).GetIDs()
	if err != nil {
		t.Fatalf("get permission ids failed: %v", err)
	}
	if len(permIDs) < 50 {
		t.Fatalf("expected seeded permissions, got %d", len(permIDs))
	}

	templates, err := (NotificationTemplate{}).GetList()
	if err != nil {
		t.Fatalf("get notification templates failed: %v", err)
	}
	if len(templates) != 9 {
		t.Fatalf("expected 9 notification templates, got %d", len(templates))
	}
}

func TestSQLiteCoreQueries(t *testing.T) {
	setupSQLiteTestDB(t)

	// 1. User CRUD + password hash as TEXT + update_time
	uid, err := (User{Account: "dev", Password: "secret", Name: "Dev", Contact: "dev@example.com"}).AddRow()
	if err != nil {
		t.Fatalf("User.AddRow failed: %v", err)
	}
	if err := (User{ID: uid, Name: "Dev Updated", Password: "newpassword", Contact: "dev2@example.com"}).EditRow(); err != nil {
		t.Fatalf("User.EditRow failed: %v", err)
	}
	devUser, err := (User{Account: "dev"}).GetDataByAccount()
	if err != nil {
		t.Fatalf("User.GetDataByAccount failed: %v", err)
	}
	if err := devUser.Validate("newpassword"); err != nil {
		t.Fatalf("User.Validate failed after EditRow: %v", err)
	}
	if err := (User{
		ID:                 uid,
		Password:           "newerpassword",
		PasswordUpdateTime: sql.NullString{String: time.Now().Format(time.DateTime), Valid: true},
	}).UpdatePassword(); err != nil {
		t.Fatalf("User.UpdatePassword failed: %v", err)
	}
	devUser, err = (User{Account: "dev"}).GetDataByAccount()
	if err != nil {
		t.Fatalf("User.GetDataByAccount after UpdatePassword failed: %v", err)
	}
	if _, err := time.Parse(time.DateTime, devUser.PasswordUpdateTime.String); err != nil {
		t.Fatalf("expected valid time.DateTime in password_update_time, got %q: %v", devUser.PasswordUpdateTime.String, err)
	}

	// 2. Server CRUD + ToggleRow transaction
	srvID, err := (Server{NamespaceID: 1, Name: "web-1", IP: "10.0.0.1", Port: 22, Owner: "root", OS: ServerOSLinux}).AddRow()
	if err != nil {
		t.Fatalf("Server.AddRow failed: %v", err)
	}
	if err := (Server{ID: srvID, State: Enable}).ToggleRow(); err != nil {
		t.Fatalf("Server.ToggleRow failed: %v", err)
	}

	// 3. Project CRUD + JSON Script + JOIN ORDER BY + REPLACE INTO
	var script ProjectScript
	script.AfterPull.Mode = "sh"
	script.AfterPull.Content = "echo hello"
	projID, err := (Project{
		NamespaceID: 1,
		Name:        "demo-app",
		RepoType:    RepoGit,
		URL:         "https://example.com/demo.git",
		Label:       "web,prod",
		Path:        "/var/www/demo",
		Branch:      "main",
		Script:      script,
	}).AddRow()
	if err != nil {
		t.Fatalf("Project.AddRow failed: %v", err)
	}

	if err := (ProjectUsers{{ProjectID: projID, UserID: 1}, {ProjectID: projID, UserID: uid}}).AddMany(); err != nil {
		t.Fatalf("ProjectUsers.AddMany failed: %v", err)
	}
	// Repeat AddMany to verify REPLACE INTO idempotency on unique index
	if err := (ProjectUsers{{ProjectID: projID, UserID: 1}}).AddMany(); err != nil {
		t.Fatalf("ProjectUsers.AddMany repeat failed: %v", err)
	}
	if err := (ProjectUser{}).AddNamespaceProjectInUserID(1, []int64{1, uid}); err != nil {
		t.Fatalf("ProjectUser.AddNamespaceProjectInUserID failed: %v", err)
	}
	if err := (ProjectServers{{ProjectID: projID, ServerID: srvID}}).AddMany(); err != nil {
		t.Fatalf("ProjectServers.AddMany failed: %v", err)
	}

	// Project.GetList with UserID > 0 triggers JOIN + ORDER BY project.id DESC
	projects, err := (Project{NamespaceID: 1, UserID: 1}).GetList()
	if err != nil {
		t.Fatalf("Project.GetList with UserID failed: %v", err)
	}
	if len(projects) != 1 || projects[0].Script.AfterPull.Content != "echo hello" {
		t.Fatalf("unexpected project list result: %+v", projects)
	}

	deployList, err := (Project{NamespaceID: 1, UserID: 1}).GetDeployList()
	if err != nil || len(deployList) != 1 {
		t.Fatalf("Project.GetDeployList failed: %v, len=%d", err, len(deployList))
	}

	// 4. PublishTrace queries (CASE WHEN, JSON_EXTRACT, SUBSTR/INSTR, NOT EXISTS)
	nowStr := time.Now().Format(time.DateTime)
	token1 := "11111111-1111-1111-1111-111111111111"
	token2 := "22222222-2222-2222-2222-222222222222"
	commitExt := `{"branch":"main","commit":"abcdef123456","message":"init","timestamp":1700000100,"diff":"README.md"}`

	if _, err := (PublishTrace{
		Token: token1, ProjectID: projID, ProjectName: "demo-app",
		Detail: "ok", State: Success, PublisherID: 1, PublisherName: "admin",
		Type: Pull, Ext: commitExt, InsertTime: nowStr,
	}).AddRow(); err != nil {
		t.Fatalf("PublishTrace.AddRow token1 failed: %v", err)
	}
	if _, err := (PublishTrace{
		Token: token2, ProjectID: projID, ProjectName: "demo-app",
		Detail: "deploy failed", State: Fail, PublisherID: 1, PublisherName: "admin",
		Type: Pull, Ext: commitExt, InsertTime: nowStr,
	}).AddRow(); err != nil {
		t.Fatalf("PublishTrace.AddRow token2 failed: %v", err)
	}

	traceList, err := (PublishTrace{NamespaceID: 1}).GetList(1, 10)
	if err != nil || len(traceList) != 2 {
		t.Fatalf("PublishTrace.GetList failed: %v, len=%d", err, len(traceList))
	}

	tokenTraces, err := (PublishTrace{Token: token2, NamespaceID: 1}).GetListByTokenInNamespace()
	if err != nil || len(tokenTraces) != 1 || tokenTraces[0].Detail != "deploy failed" {
		t.Fatalf("PublishTrace.GetListByTokenInNamespace failed: %v, traces=%+v", err, tokenTraces)
	}

	previewOk, pageOk, err := (PublishTrace{ProjectID: projID, State: 1}).GetPreview(
		"main", "abcdef", "README.md",
		[]string{"1700000000", "1700000200"},
		[]string{"2020-01-01 00:00:00", "2099-01-01 00:00:00"},
		Pagination{Page: 1, Rows: 10},
	)
	if err != nil {
		t.Fatalf("PublishTrace.GetPreview(state=1) failed: %v", err)
	}
	if len(previewOk) != 1 || pageOk.Total != 1 || !strings.Contains(previewOk[0].Ext, "abcdef123456") {
		t.Fatalf("unexpected GetPreview(state=1): list=%+v, total=%d", previewOk, pageOk.Total)
	}

	previewFail, pageFail, err := (PublishTrace{ProjectID: projID, State: 0}).GetPreview(
		"", "", "", nil, nil, Pagination{Page: 1, Rows: 10},
	)
	if err != nil || len(previewFail) != 1 || pageFail.Total != 1 {
		t.Fatalf("PublishTrace.GetPreview(state=0) failed: %v, len=%d, total=%d", err, len(previewFail), pageFail.Total)
	}

	// 5. Monitor JSON + trigger-driven update_time
	monID, err := (Monitor{
		NamespaceID: 1,
		Name:        "health",
		Type:        1,
		Target:      MonitorTarget{Items: []string{"https://example.com"}, Timeout: 5 * time.Second},
		Second:      10,
		Times:       3,
	}).AddRow()
	if err != nil {
		t.Fatalf("Monitor.AddRow failed: %v", err)
	}
	const staleTime = "2020-01-01 00:00:00"
	if _, err := DB.Exec("UPDATE `monitor` SET `update_time` = ? WHERE `id` = ?", staleTime, monID); err != nil {
		t.Fatalf("backdate monitor update_time failed: %v", err)
	}
	if err := (Monitor{
		ID:     monID,
		Name:   "health-v2",
		Type:   1,
		Target: MonitorTarget{Items: []string{"https://example.org"}, Timeout: 10 * time.Second},
		Second: 15,
		Times:  2,
	}).EditRow(); err != nil {
		t.Fatalf("Monitor.EditRow failed: %v", err)
	}
	monitors, err := (Monitor{State: Enable}).GetAllByState()
	if err != nil || len(monitors) != 1 || monitors[0].Name != "health-v2" || monitors[0].UpdateTime == "" || monitors[0].UpdateTime == staleTime {
		t.Fatalf("Monitor.GetAllByState unexpected (trigger should refresh update_time): err=%v, monitors=%+v", err, monitors)
	}

	// Explicit update_time should be preserved by trigger WHEN condition
	const explicitTime = "2025-05-05 05:05:05"
	if err := (PublishTrace{Token: token1, UpdateTime: explicitTime}).EditUpdateTimeByToken(); err != nil {
		t.Fatalf("PublishTrace.EditUpdateTimeByToken failed: %v", err)
	}
	updatedTraces, err := (PublishTrace{Token: token1, NamespaceID: 1}).GetListByTokenInNamespace()
	if err != nil || len(updatedTraces) != 1 || updatedTraces[0].UpdateTime != explicitTime {
		t.Fatalf("expected explicit update_time %q preserved, got err=%v traces=%+v", explicitTime, err, updatedTraces)
	}

	// 6. ServerAgentLog GetCycleValue (empty + non-empty)
	emptyVal, err := (ServerAgentLog{ServerID: srvID, Item: "cpu"}).GetCycleValue(5, "avg")
	if err != nil || emptyVal != "" {
		t.Fatalf("expected empty cycle value without error, got val=%q err=%v", emptyVal, err)
	}
	for _, v := range []string{"20", "40", "60"} {
		if err := (ServerAgentLog{
			ServerID:   srvID,
			Type:       1,
			Item:       "cpu",
			Value:      v,
			ReportTime: time.Now().Format(time.DateTime),
		}).AddRow(); err != nil {
			t.Fatalf("ServerAgentLog.AddRow failed: %v", err)
		}
	}
	avgVal, err := (ServerAgentLog{ServerID: srvID, Item: "cpu"}).GetCycleValue(5, "avg")
	if err != nil || avgVal == "" {
		t.Fatalf("ServerAgentLog.GetCycleValue(avg) failed: val=%q err=%v", avgVal, err)
	}

	// 7. OperationLog / SftpLog / TerminalLog JOIN + ORDER BY table.id DESC
	if err := (OperationLog{
		NamespaceID: 1, UserID: 1, Router: "/deploy", API: "/deploy/publish",
		RequestTime: nowStr, RequestData: "{}", ResponseTime: nowStr, ResponseData: "{}",
	}).AddRow(); err != nil {
		t.Fatalf("OperationLog.AddRow failed: %v", err)
	}
	opLogs, err := (OperationLog{NamespaceID: 1}).GetList(1, 10)
	if err != nil || len(opLogs) != 1 {
		t.Fatalf("OperationLog.GetList failed: %v, len=%d", err, len(opLogs))
	}

	if err := (SftpLog{
		NamespaceID: 1, UserID: 1, ServerID: srvID,
		RemoteAddr: "127.0.0.1", UserAgent: "test", Type: SftpLogTypeRead, Path: "/tmp",
	}).AddRow(); err != nil {
		t.Fatalf("SftpLog.AddRow failed: %v", err)
	}
	sftpLogs, err := (SftpLog{NamespaceID: 1}).GetList(1, 10)
	if err != nil || len(sftpLogs) != 1 {
		t.Fatalf("SftpLog.GetList failed: %v, len=%d", err, len(sftpLogs))
	}

	tlID, err := (TerminalLog{
		NamespaceID: 1, UserID: 1, ServerID: srvID,
		RemoteAddr: "127.0.0.1", UserAgent: "test", StartTime: nowStr,
	}).AddRow()
	if err != nil {
		t.Fatalf("TerminalLog.AddRow failed: %v", err)
	}
	if err := (TerminalLog{ID: tlID, EndTime: nowStr}).EditRow(); err != nil {
		t.Fatalf("TerminalLog.EditRow failed: %v", err)
	}
	termLogs, err := (TerminalLog{NamespaceID: 1}).GetList(1, 10)
	if err != nil || len(termLogs) != 1 {
		t.Fatalf("TerminalLog.GetList failed: %v, len=%d", err, len(termLogs))
	}

	// 8. ProjectTask (reserved keyword `commit`)
	taskID, err := (ProjectTask{
		ProjectID: projID,
		Branch:    "main",
		CommitID:  "abcdef123456",
		Date:      nowStr,
		Creator:   "admin",
		CreatorID: 1,
	}).AddRow()
	if err != nil {
		t.Fatalf("ProjectTask.AddRow failed: %v", err)
	}
	tasks, taskPage, err := (ProjectTask{ProjectID: projID}).GetListByProjectID(Pagination{Page: 1, Rows: 10})
	if err != nil || len(tasks) != 1 || taskPage.Total != 1 || tasks[0].CommitID != "abcdef123456" {
		t.Fatalf("ProjectTask.GetListByProjectID failed: err=%v tasks=%+v total=%d", err, tasks, taskPage.Total)
	}
	dueTasks, err := (ProjectTask{}).GetNotRunListLTDate(time.Now().Add(time.Minute).Format(time.DateTime))
	if err != nil || len(dueTasks) != 1 {
		t.Fatalf("ProjectTask.GetNotRunListLTDate failed: err=%v len=%d", err, len(dueTasks))
	}
	if err := (ProjectTask{ID: taskID}).SetRun(); err != nil {
		t.Fatalf("ProjectTask.SetRun failed: %v", err)
	}

	// 9. Role.DeleteRow transaction
	roleID, err := (Role{Name: "qa", Description: "tester"}).AddRow()
	if err != nil {
		t.Fatalf("Role.AddRow failed: %v", err)
	}
	if err := (Role{ID: roleID}).DeleteRow(); err != nil {
		t.Fatalf("Role.DeleteRow failed: %v", err)
	}
}

func TestNamespaceUserDeleteProjectBindings(t *testing.T) {
	db := setupSQLiteTestDB(t)
	_, err := db.Exec(`
		INSERT INTO namespace_user (id, namespace_id, user_id) VALUES (5, 1, 2), (6, 2, 2);
		INSERT INTO project (id, namespace_id, script) VALUES (1, 1, '{}'), (2, 1, '{}'), (3, 2, '{}');
		INSERT INTO project_user (project_id, user_id) VALUES (1, 1), (1, 2), (2, 2), (3, 2);
	`)
	if err != nil {
		t.Fatal(err)
	}
	if err := (NamespaceUser{ID: 5}).DeleteRow(); err != nil {
		t.Fatal(err)
	}

	if _, err := (NamespaceUser{ID: 5}).GetData(); err != sql.ErrNoRows {
		t.Fatalf("expected membership to be removed, got %v", err)
	}
	if _, err := (NamespaceUser{ID: 6}).GetData(); err != nil {
		t.Fatalf("other namespace membership missing: %v", err)
	}
	for _, tc := range []struct {
		projectID, userID int64
		want              bool
	}{{1, 1, true}, {1, 2, false}, {2, 2, false}, {3, 2, true}} {
		var got bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM project_user WHERE project_id = ? AND user_id = ?)", tc.projectID, tc.userID).Scan(&got)
		if err != nil || got != tc.want {
			t.Errorf("project %d user %d: bound=%v, want %v (err=%v)", tc.projectID, tc.userID, got, tc.want, err)
		}
	}
}

func TestStaleProjectUserMigration(t *testing.T) {
	db := setupSQLiteTestDB(t)
	_, err := db.Exec(`
		INSERT INTO namespace_user (namespace_id, user_id) VALUES (2, 2);
		INSERT INTO project (id, namespace_id, script) VALUES (1, 1, '{}'), (2, 2, '{}');
		INSERT INTO project_user (project_id, user_id) VALUES (1, 1), (1, 2), (2, 2), (999, 1);
	`)
	if err != nil {
		t.Fatal(err)
	}
	if err := Update("1.20.4"); err != nil {
		t.Fatalf("Update(1.20.4) failed: %v", err)
	}
	for _, tc := range []struct {
		projectID, userID int64
		want              bool
	}{{1, 1, true}, {1, 2, false}, {2, 2, true}, {999, 1, false}} {
		var got bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM project_user WHERE project_id = ? AND user_id = ?)", tc.projectID, tc.userID).Scan(&got)
		if err != nil || got != tc.want {
			t.Errorf("project %d user %d: bound=%v, want %v (err=%v)", tc.projectID, tc.userID, got, tc.want, err)
		}
	}
	sc, err := (SystemConfig{Key: "version"}).GetDataByKey()
	if err != nil || sc.Value != "1.20.4" {
		t.Fatalf("expected system_config version 1.20.4, got %q (err=%v)", sc.Value, err)
	}
}

func TestNamespaceUserDeleteRollback(t *testing.T) {
	db := setupSQLiteTestDB(t)
	_, err := db.Exec(`
		INSERT INTO project (id, namespace_id, script) VALUES (1, 1, '{}');
		INSERT INTO project_user (project_id, user_id) VALUES (1, 1);
		CREATE TRIGGER fail_delete BEFORE DELETE ON namespace_user
		BEGIN SELECT RAISE(ABORT, 'failed to remove membership'); END;
	`)
	if err != nil {
		t.Fatal(err)
	}
	if err := (NamespaceUser{ID: 1}).DeleteRow(); err == nil {
		t.Fatal("expected membership deletion to fail")
	}
	var bound bool
	err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM project_user WHERE project_id = 1 AND user_id = 1)").Scan(&bound)
	if err != nil || !bound {
		t.Fatalf("expected project binding to survive rollback, got bound=%v, err=%v", bound, err)
	}
}

func TestSQLiteConcurrentReadsAndWrites(t *testing.T) {
	setupSQLiteTestDB(t)

	const workers = 8
	const perWorker = 10
	var wg sync.WaitGroup
	errCh := make(chan error, workers*perWorker*2)

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				if err := (ServerAgentLog{
					ServerID:   1,
					Type:       1,
					Item:       fmt.Sprintf("metric_%d", id),
					Value:      "42",
					ReportTime: time.Now().Format(time.DateTime),
				}).AddRow(); err != nil {
					errCh <- err
					return
				}
				if _, err := (User{}).GetList(); err != nil {
					errCh <- err
					return
				}
			}
		}(w)
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent sqlite operation failed: %v", err)
	}
}

func TestProjectGetDataIncludesState(t *testing.T) {
	setupSQLiteTestDB(t)

	projID, err := (Project{
		NamespaceID: 1,
		Name:        "webhook-demo",
		RepoType:    RepoGit,
		URL:         "https://example.com/demo.git",
		Path:        "/var/www/demo",
		Branch:      "main",
	}).AddRow()
	if err != nil {
		t.Fatalf("Project.AddRow failed: %v", err)
	}

	got, err := (Project{ID: projID}).GetData()
	if err != nil {
		t.Fatalf("Project.GetData failed: %v", err)
	}
	if got.State != Enable {
		t.Fatalf("expected GetData().State == Enable (%d), got %d", Enable, got.State)
	}

	gotNS, err := (Project{ID: projID, NamespaceID: 1}).GetNamespaceData()
	if err != nil {
		t.Fatalf("Project.GetNamespaceData failed: %v", err)
	}
	if gotNS.State != Enable {
		t.Fatalf("expected GetNamespaceData().State == Enable (%d), got %d", Enable, gotNS.State)
	}

	if err := (Project{ID: projID}).RemoveRow(); err != nil {
		t.Fatalf("Project.RemoveRow failed: %v", err)
	}

	got, err = (Project{ID: projID}).GetData()
	if err != nil {
		t.Fatalf("Project.GetData after disable failed: %v", err)
	}
	if got.State != Disable {
		t.Fatalf("expected GetData().State == Disable (%d), got %d", Disable, got.State)
	}

	gotNS, err = (Project{ID: projID, NamespaceID: 1}).GetNamespaceData()
	if err != nil {
		t.Fatalf("Project.GetNamespaceData after disable failed: %v", err)
	}
	if gotNS.State != Disable {
		t.Fatalf("expected GetNamespaceData().State == Disable (%d), got %d", Disable, gotNS.State)
	}
}
