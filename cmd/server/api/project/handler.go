// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package project

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	log "github.com/sirupsen/logrus"
	"github.com/zhenorzz/goploy/cmd/server/api"
	"github.com/zhenorzz/goploy/cmd/server/api/middleware"
	"github.com/zhenorzz/goploy/config"
	"github.com/zhenorzz/goploy/internal/model"
	"github.com/zhenorzz/goploy/internal/pipeline/docker"
	"github.com/zhenorzz/goploy/internal/pkg"
	"github.com/zhenorzz/goploy/internal/repo"
	"github.com/zhenorzz/goploy/internal/server"
	"github.com/zhenorzz/goploy/internal/server/response"
	"gopkg.in/yaml.v3"
)

type Project api.API

func (p Project) Handler() []server.Route {
	return []server.Route{
		server.NewRoute("/project/getList", http.MethodGet, p.GetList).Permissions(config.ShowProjectPage),
		server.NewRoute("/project/getLabelList", http.MethodGet, p.GetLabelList),
		server.NewRoute("/project/pingRepos", http.MethodGet, p.PingRepos).Permissions(config.AddProject, config.EditProject),
		server.NewRoute("/project/getRemoteBranchList", http.MethodGet, p.GetRemoteBranchList).Permissions(config.AddProject, config.EditProject),
		server.NewRoute("/project/getBindServerList", http.MethodGet, p.GetBindServerList).Permissions(config.ShowProjectPage, config.ShowDeployPage),
		server.NewRoute("/project/getBindUserList", http.MethodGet, p.GetBindUserList).Permissions(config.ShowProjectPage, config.ShowDeployPage),
		server.NewRoute("/project/getProjectFileList", http.MethodGet, p.GetProjectFileList).Permissions(config.FileSync),
		server.NewRoute("/project/getProjectFileContent", http.MethodGet, p.GetProjectFileContent).Permissions(config.FileSync),
		server.NewRoute("/project/getReposFileList", http.MethodGet, p.GetReposFileList).Permissions(config.FileCompare),
		server.NewRoute("/project/add", http.MethodPost, p.Add).Permissions(config.AddProject).LogFunc(middleware.AddOPLog),
		server.NewRoute("/project/edit", http.MethodPut, p.Edit).Permissions(config.EditProject).LogFunc(middleware.AddOPLog),
		server.NewRoute("/project/setAutoDeploy", http.MethodPut, p.SetAutoDeploy).Permissions(config.SwitchProjectWebhook).LogFunc(middleware.AddOPLog),
		server.NewRoute("/project/remove", http.MethodDelete, p.Remove).Permissions(config.DeleteProject).LogFunc(middleware.AddOPLog),
		server.NewRoute("/project/uploadFile", http.MethodPost, p.UploadFile).Permissions(config.FileSync).LogFunc(middleware.AddOPLog),
		server.NewRoute("/project/removeFile", http.MethodDelete, p.RemoveFile).Permissions(config.FileSync).LogFunc(middleware.AddOPLog),
		server.NewRoute("/project/addFile", http.MethodPost, p.AddFile).Permissions(config.FileSync).LogFunc(middleware.AddOPLog),
		server.NewRoute("/project/editFile", http.MethodPut, p.EditFile).Permissions(config.FileSync).LogFunc(middleware.AddOPLog),
		server.NewRoute("/project/addTask", http.MethodPost, p.AddTask).Permissions(config.DeployTask).LogFunc(middleware.AddOPLog),
		server.NewRoute("/project/removeTask", http.MethodDelete, p.RemoveTask).Permissions(config.DeployTask).LogFunc(middleware.AddOPLog),
		server.NewRoute("/project/getTaskList", http.MethodGet, p.GetTaskList).Permissions(config.DeployTask),
		server.NewRoute("/project/getReviewList", http.MethodGet, p.GetReviewList).Permissions(config.DeployReview),
		server.NewRoute("/project/getProcessList", http.MethodGet, p.GetProcessList).Permissions(config.ProcessManager),
		server.NewRoute("/project/addProcess", http.MethodPost, p.AddProcess).Permissions(config.ProcessManager).LogFunc(middleware.AddOPLog),
		server.NewRoute("/project/editProcess", http.MethodPut, p.EditProcess).Permissions(config.ProcessManager).LogFunc(middleware.AddOPLog),
		server.NewRoute("/project/deleteProcess", http.MethodDelete, p.DeleteProcess).Permissions(config.ProcessManager).LogFunc(middleware.AddOPLog),
	}
}

// GetLabelList lists all project's labels
// @Summary List all project's labels
// @Tags Project
// @Produce json
// @Success 200 {object} response.JSON{data=project.GetLabelList.RespData}
// @Router /project/getLabelList [get]
func (Project) GetLabelList(gp *server.Goploy) server.Response {
	var list []string
	var err error
	if _, ok := gp.Namespace.PermissionIDs[config.GetAllProjectList]; ok {
		list, err = model.Project{NamespaceID: gp.Namespace.ID}.GetLabelList()
	} else {
		list, err = model.Project{NamespaceID: gp.Namespace.ID, UserID: gp.UserInfo.ID}.GetLabelList()
	}
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	type RespData struct {
		List []string `json:"list"`
	}
	return response.JSON{
		Data: RespData{List: list},
	}
}

// GetList lists all projects
// @Summary List all projects
// @Tags Project
// @Produce json
// @Success 200 {object} response.JSON{data=project.GetList.RespData}
// @Router /project/getList [get]
func (Project) GetList(gp *server.Goploy) server.Response {
	var projectList model.Projects
	var err error
	if _, ok := gp.Namespace.PermissionIDs[config.GetAllProjectList]; ok {
		projectList, err = model.Project{NamespaceID: gp.Namespace.ID}.GetList()
	} else {
		projectList, err = model.Project{NamespaceID: gp.Namespace.ID, UserID: gp.UserInfo.ID}.GetList()
	}
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	type RespData struct {
		Projects model.Projects `json:"list"`
	}
	return response.JSON{
		Data: RespData{Projects: projectList},
	}
}

// PingRepos ping the repository
// @Summary Ping the repository
// @Tags Project
// @Produce json
// @Param request query project.PingRepos.ReqData true "query params"
// @Success 200 {object} response.JSON
// @Router /project/pingRepos [get]
func (Project) PingRepos(gp *server.Goploy) server.Response {
	type ReqData struct {
		URL      string `schema:"url"`
		RepoType string `schema:"repoType" validate:"required"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if err := repo.ValidateRepoURL(reqData.RepoType, reqData.URL); err != nil {
		log.Error(fmt.Sprintf("pingRepos url validation failed: %s", err.Error()))
		return response.JSON{Code: response.Error, Message: "repository is not accessible"}
	}

	if strings.HasPrefix(reqData.URL, "git@") {
		host := strings.Split(strings.TrimPrefix(reqData.URL, "git@"), ":")[0]
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return response.JSON{Code: response.Error, Message: err.Error()}
		}
		knownHostsPath := homeDir + "/.ssh/known_hosts"
		var cmdOutbuf, cmdErrbuf bytes.Buffer
		cmd := exec.Command("ssh-keygen", "-F", host, "-f", knownHostsPath)
		cmd.Stdout = &cmdOutbuf
		cmd.Stderr = &cmdErrbuf
		if err := cmd.Run(); err != nil {
			cmdOutbuf.Reset()
			cmdErrbuf.Reset()
			cmd := exec.Command("ssh-keyscan", "--", host)
			cmd.Stdout = &cmdOutbuf
			cmd.Stderr = &cmdErrbuf
			if err := cmd.Run(); err != nil {
				log.Error(fmt.Sprintf("repo keyscan failed: %s", cmdErrbuf.String()))
				return response.JSON{Code: response.Error, Message: "repository is not accessible"}
			}
			f, err := os.OpenFile(knownHostsPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				return response.JSON{Code: response.Error, Message: err.Error()}
			}
			defer f.Close()
			if _, err := f.Write(cmdOutbuf.Bytes()); err != nil {
				return response.JSON{Code: response.Error, Message: err.Error()}
			}
		}
	}

	r, err := repo.GetRepo(reqData.RepoType)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if err := r.Ping(reqData.URL); err != nil {
		log.Error(fmt.Sprintf("pingRepos ping failed: %s", err.Error()))
		return response.JSON{Code: response.Error, Message: "repository is not accessible"}
	}

	return response.JSON{}
}

// GetRemoteBranchList lists all remote branches
// @Summary List all remote branches
// @Tags Project
// @Produce json
// @Param request query project.GetRemoteBranchList.ReqData true "query params"
// @Success 200 {object} response.JSON{data=project.GetRemoteBranchList.RespData}
// @Router /project/getRemoteBranchList [get]
func (Project) GetRemoteBranchList(gp *server.Goploy) server.Response {
	type ReqData struct {
		URL      string `schema:"url"`
		RepoType string `schema:"repoType" validate:"required"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if err := repo.ValidateRepoURL(reqData.RepoType, reqData.URL); err != nil {
		log.Error(fmt.Sprintf("getRemoteBranchList url validation failed: %s", err.Error()))
		return response.JSON{Code: response.Error, Message: "repository is not accessible"}
	}

	if strings.HasPrefix(reqData.URL, "git@") {
		host := strings.Split(strings.TrimPrefix(reqData.URL, "git@"), ":")[0]
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return response.JSON{Code: response.Error, Message: err.Error()}
		}
		knownHostsPath := homeDir + "/.ssh/known_hosts"
		var cmdOutbuf, cmdErrbuf bytes.Buffer
		cmd := exec.Command("ssh-keygen", "-F", host, "-f", knownHostsPath)
		cmd.Stdout = &cmdOutbuf
		cmd.Stderr = &cmdErrbuf
		if err := cmd.Run(); err != nil {
			cmdOutbuf.Reset()
			cmdErrbuf.Reset()
			cmd := exec.Command("ssh-keyscan", "--", host)
			cmd.Stdout = &cmdOutbuf
			cmd.Stderr = &cmdErrbuf
			if err := cmd.Run(); err != nil {
				log.Error(fmt.Sprintf("repo keyscan failed: %s", cmdErrbuf.String()))
				return response.JSON{Code: response.Error, Message: "repository is not accessible"}
			}
			f, err := os.OpenFile(knownHostsPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				return response.JSON{Code: response.Error, Message: err.Error()}
			}
			defer f.Close()
			if _, err := f.Write(cmdOutbuf.Bytes()); err != nil {
				return response.JSON{Code: response.Error, Message: err.Error()}
			}
		}
	}

	r, err := repo.GetRepo(reqData.RepoType)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	list, err := r.RemoteBranchList(reqData.URL)
	if err != nil {
		log.Error(fmt.Sprintf("getRemoteBranchList failed: %s", err.Error()))
		return response.JSON{Code: response.Error, Message: "repository is not accessible"}
	}

	type RespData struct {
		Branch []string `json:"branch"`
	}
	return response.JSON{Data: RespData{Branch: list}}
}

// GetBindServerList lists all binding servers
// @Summary List all binding servers
// @Tags Project
// @Produce json
// @Param id path int true "project id"
// @Success 200 {object} response.JSON{data=project.GetBindServerList.RespData}
// @Router /project/getBindServerList [get]
func (Project) GetBindServerList(gp *server.Goploy) server.Response {
	id, err := strconv.ParseInt(gp.URLQuery.Get("id"), 10, 64)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if _, err := api.CheckProjectAccess(gp, id, config.GetAllProjectList, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}
	projectServers, err := model.ProjectServer{ProjectID: id}.GetBindServerListByProjectID()
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	type RespData struct {
		ProjectServers model.ProjectServers `json:"list"`
	}
	return response.JSON{
		Data: RespData{ProjectServers: projectServers},
	}
}

// GetBindUserList lists all binding users
// @Summary List all binding users
// @Tags Project
// @Produce json
// @Param id path int true "project id"
// @Success 200 {object} response.JSON{data=project.GetBindUserList.RespData}
// @Router /project/getBindUserList [get]
func (Project) GetBindUserList(gp *server.Goploy) server.Response {
	id, err := strconv.ParseInt(gp.URLQuery.Get("id"), 10, 64)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if _, err := api.CheckProjectAccess(gp, id, config.GetAllProjectList, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}
	projectUsers, err := model.ProjectUser{ProjectID: id}.GetBindUserListByProjectID()
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	type RespData struct {
		ProjectUsers model.ProjectUsers `json:"list"`
	}
	return response.JSON{
		Data: RespData{ProjectUsers: projectUsers},
	}
}

// GetProjectFileList lists all project files
// @Summary List all project files
// @Tags Project
// @Produce json
// @Param id path int true "project id"
// @Success 200 {object} response.JSON{data=project.GetProjectFileList.RespData}
// @Router /project/getProjectFileList [get]
func (Project) GetProjectFileList(gp *server.Goploy) server.Response {
	id, err := strconv.ParseInt(gp.URLQuery.Get("id"), 10, 64)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if _, err := api.CheckProjectAccess(gp, id, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}
	projectFiles, err := model.ProjectFile{ProjectID: id}.GetListByProjectID()
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	type RespData struct {
		ProjectFiles model.ProjectFiles `json:"list"`
	}
	return response.JSON{
		Data: RespData{ProjectFiles: projectFiles},
	}
}

// GetProjectFileContent shows the project file content
// @Summary Show the project file content
// @Tags Project
// @Produce json
// @Param id path int true "project id"
// @Success 200 {object} response.JSON{data=project.GetProjectFileContent.RespData}
// @Router /project/getProjectFileContent [get]
func (Project) GetProjectFileContent(gp *server.Goploy) server.Response {
	id, err := strconv.ParseInt(gp.URLQuery.Get("id"), 10, 64)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	projectFileData, err := model.ProjectFile{ID: id, NamespaceID: gp.Namespace.ID}.GetNamespaceData()
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if _, err := api.CheckProjectAccess(gp, projectFileData.ProjectID, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}
	filePath, _, err := pkg.ResolvePath(config.GetProjectFilePath(projectFileData.ProjectID), projectFileData.Filename)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	fileBytes, err := os.ReadFile(filePath)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	type RespData struct {
		Content string `json:"content"`
	}
	return response.JSON{
		Data: RespData{Content: string(fileBytes)},
	}
}

// GetReposFileList lists repository files
// @Summary List repository files
// @Tags Project
// @Produce json
// @Param request query project.GetReposFileList.ReqData true "query params"
// @Success 200 {object} response.JSON{data=[]project.GetReposFileList.fileInfo}
// @Router /project/getReposFileList [get]
func (Project) GetReposFileList(gp *server.Goploy) server.Response {
	type ReqData struct {
		ID   int64  `schema:"id" validate:"required,gt=0"`
		Path string `schema:"path" validate:"required"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if _, err := api.CheckProjectAccess(gp, reqData.ID, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	repositoryPath := config.GetProjectPath(reqData.ID)
	// The file compare dialog addresses the repository root as "/".
	if logicalPath := strings.Trim(reqData.Path, `/\`); logicalPath != "" {
		resolvedPath, _, err := pkg.ResolvePath(repositoryPath, reqData.Path)
		if err != nil {
			return response.JSON{Code: response.Error, Message: err.Error()}
		}
		repositoryPath = resolvedPath
	}

	files, err := os.ReadDir(repositoryPath)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	type fileInfo struct {
		Name    string `json:"name"`
		Size    int64  `json:"size"`
		Mode    string `json:"mode"`
		ModTime string `json:"modTime"`
		IsDir   bool   `json:"isDir"`
	}
	var fileList []fileInfo
	for _, file := range files {
		fileDetail, err := file.Info()
		if err != nil {
			return response.JSON{Code: response.Error, Message: err.Error()}
		}

		fileList = append(fileList, fileInfo{
			Name:    file.Name(),
			Size:    fileDetail.Size(),
			Mode:    file.Type().String(),
			ModTime: fileDetail.ModTime().Format("2006-01-02 15:04:05"),
			IsDir:   file.IsDir(),
		})
	}

	return response.JSON{Data: fileList}
}

// Add adds a project
// @Summary Add a project
// @Tags Project
// @Produce json
// @Param request body project.Add.ReqData true "body params"
// @Success 200 {object} response.JSON
// @Router /project/add [post]
func (Project) Add(gp *server.Goploy) server.Response {
	type ReqData struct {
		Name                string              `json:"name" validate:"required"`
		RepoType            string              `json:"repoType" validate:"required,oneof=git svn ftp sftp empty"`
		URL                 string              `json:"url"`
		Label               string              `json:"label"`
		Path                string              `json:"path" validate:"required"`
		Environment         uint8               `json:"environment" validate:"required"`
		Branch              string              `json:"branch" validate:"required"`
		SymlinkPath         string              `json:"symlinkPath"`
		SymlinkBackupNumber uint8               `json:"symlinkBackupNumber"`
		Review              uint8               `json:"review"`
		ReviewURL           string              `json:"reviewURL"`
		Script              model.ProjectScript `json:"script"`
		TransferType        string              `json:"transferType"`
		TransferOption      string              `json:"transferOption"`
		DeployServerMode    string              `json:"deployServerMode"`
		ServerIDs           []int64             `json:"serverIds"`
		UserIDs             []int64             `json:"userIds"`
		NotifyType          uint8               `json:"notifyType"`
		NotifyTarget        string              `json:"notifyTarget"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if _, err := pkg.ParseCommandLine(reqData.TransferOption); err != nil {
		return response.JSON{Code: response.Error, Message: "Invalid transfer option format"}
	}

	if err := verifyProjectScript(reqData.Script); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if reqData.RepoType != model.RepoEmpty && reqData.URL != "" {
		if err := repo.ValidateRepoURLSyntax(reqData.RepoType, reqData.URL); err != nil {
			return response.JSON{Code: response.Error, Message: err.Error()}
		}
	}

	for _, serverID := range reqData.ServerIDs {
		if _, err := (model.Server{ID: serverID, NamespaceID: gp.Namespace.ID}).GetNamespaceData(); err != nil {
			return response.JSON{Code: response.Deny, Message: "no permission to bind server"}
		}
	}
	for _, userID := range reqData.UserIDs {
		if _, err := (model.NamespaceUser{NamespaceID: gp.Namespace.ID, UserID: userID}).GetDataByUserNamespace(); err != nil {
			return response.JSON{Code: response.Deny, Message: "no permission to bind user"}
		}
	}

	projectID, err := model.Project{
		NamespaceID:         gp.Namespace.ID,
		Name:                reqData.Name,
		RepoType:            reqData.RepoType,
		URL:                 reqData.URL,
		Label:               reqData.Label,
		Path:                reqData.Path,
		Environment:         reqData.Environment,
		Branch:              reqData.Branch,
		SymlinkPath:         reqData.SymlinkPath,
		SymlinkBackupNumber: reqData.SymlinkBackupNumber,
		Review:              reqData.Review,
		ReviewURL:           reqData.ReviewURL,
		Script:              reqData.Script,
		TransferType:        reqData.TransferType,
		TransferOption:      reqData.TransferOption,
		DeployServerMode:    reqData.DeployServerMode,
		NotifyType:          reqData.NotifyType,
		NotifyTarget:        reqData.NotifyTarget,
	}.AddRow()

	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	projectServersModel := model.ProjectServers{}
	for _, serverID := range reqData.ServerIDs {
		projectServerModel := model.ProjectServer{
			ProjectID: projectID,
			ServerID:  serverID,
		}
		projectServersModel = append(projectServersModel, projectServerModel)
	}
	if err := projectServersModel.AddMany(); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	projectUsersModel := model.ProjectUsers{}
	for _, userID := range reqData.UserIDs {
		projectUserModel := model.ProjectUser{
			ProjectID: projectID,
			UserID:    userID,
		}
		projectUsersModel = append(projectUsersModel, projectUserModel)
	}
	if err := projectUsersModel.AddMany(); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	return response.JSON{}
}

// Edit edits the project
// @Summary Edit the project
// @Tags Project
// @Produce json
// @Param request body project.Edit.ReqData true "body params"
// @Success 200 {object} response.JSON
// @Router /project/edit [put]
func (Project) Edit(gp *server.Goploy) server.Response {
	type ReqData struct {
		ID                  int64               `json:"id" validate:"required,gt=0"`
		Name                string              `json:"name"`
		RepoType            string              `json:"repoType" validate:"required,oneof=git svn ftp sftp empty"`
		URL                 string              `json:"url"`
		Label               string              `json:"label"`
		Path                string              `json:"path"`
		SymlinkPath         string              `json:"symlinkPath"`
		SymlinkBackupNumber uint8               `json:"symlinkBackupNumber"`
		Review              uint8               `json:"review"`
		ReviewURL           string              `json:"reviewURL"`
		Environment         uint8               `json:"environment"`
		Branch              string              `json:"branch"`
		ServerIDs           []int64             `json:"serverIds"`
		UserIDs             []int64             `json:"userIds"`
		Script              model.ProjectScript `json:"script"`
		TransferType        string              `json:"transferType"`
		TransferOption      string              `json:"transferOption"`
		DeployServerMode    string              `json:"deployServerMode"`
		NotifyType          uint8               `json:"notifyType"`
		NotifyTarget        string              `json:"notifyTarget"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if _, err := pkg.ParseCommandLine(reqData.TransferOption); err != nil {
		return response.JSON{Code: response.Error, Message: "Invalid option format"}
	}

	if err := verifyProjectScript(reqData.Script); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if reqData.RepoType != model.RepoEmpty && reqData.URL != "" {
		if err := repo.ValidateRepoURLSyntax(reqData.RepoType, reqData.URL); err != nil {
			return response.JSON{Code: response.Error, Message: err.Error()}
		}
	}

	projectData, err := api.CheckProjectAccess(gp, reqData.ID, config.GetAllProjectList)
	if err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	for _, serverID := range reqData.ServerIDs {
		if _, err := (model.Server{ID: serverID, NamespaceID: gp.Namespace.ID}).GetNamespaceData(); err != nil {
			return response.JSON{Code: response.Deny, Message: "no permission to bind server"}
		}
	}
	for _, userID := range reqData.UserIDs {
		if _, err := (model.NamespaceUser{NamespaceID: gp.Namespace.ID, UserID: userID}).GetDataByUserNamespace(); err != nil {
			return response.JSON{Code: response.Deny, Message: "no permission to bind user"}
		}
	}

	err = model.Project{
		ID:                  reqData.ID,
		Name:                reqData.Name,
		RepoType:            reqData.RepoType,
		URL:                 reqData.URL,
		Label:               reqData.Label,
		Path:                reqData.Path,
		Environment:         reqData.Environment,
		Branch:              reqData.Branch,
		SymlinkPath:         reqData.SymlinkPath,
		SymlinkBackupNumber: reqData.SymlinkBackupNumber,
		Review:              reqData.Review,
		ReviewURL:           reqData.ReviewURL,
		Script:              reqData.Script,
		TransferType:        reqData.TransferType,
		TransferOption:      reqData.TransferOption,
		DeployServerMode:    reqData.DeployServerMode,
		NotifyType:          reqData.NotifyType,
		NotifyTarget:        reqData.NotifyTarget,
	}.EditRow()
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if reqData.URL != projectData.URL {
		srcPath := config.GetProjectPath(projectData.ID)
		_, err := os.Stat(srcPath)
		if err == nil || os.IsNotExist(err) == false {
			cmd := exec.Command("git", "remote", "set-url", "origin", "--", reqData.URL)
			cmd.Dir = srcPath
			if err := cmd.Run(); err != nil {
				return response.JSON{Code: response.Error, Message: "Project change url fail, you can do it manually, reason: " + err.Error()}
			}
		}
	}

	if err := (model.ProjectServer{ProjectID: projectData.ID}).DeleteByProjectID(); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	projectServersModel := model.ProjectServers{}
	for _, serverID := range reqData.ServerIDs {
		projectServerModel := model.ProjectServer{
			ProjectID: projectData.ID,
			ServerID:  serverID,
		}
		projectServersModel = append(projectServersModel, projectServerModel)
	}
	if err := projectServersModel.AddMany(); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if err := (model.ProjectUser{ProjectID: projectData.ID}).DeleteByProjectID(); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	projectUsersModel := model.ProjectUsers{}
	for _, userID := range reqData.UserIDs {
		projectUserModel := model.ProjectUser{
			ProjectID: projectData.ID,
			UserID:    userID,
		}
		projectUsersModel = append(projectUsersModel, projectUserModel)
	}
	if err := projectUsersModel.AddMany(); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	return response.JSON{}
}

// SetAutoDeploy updates project set auto_deploy
// @Summary Update project set auto_deploy
// @Tags Project
// @Produce json
// @Param request body project.SetAutoDeploy.ReqData true "body params"
// @Success 200 {object} response.JSON
// @Router /project/setAutoDeploy [put]
func (Project) SetAutoDeploy(gp *server.Goploy) server.Response {
	type ReqData struct {
		ID         int64 `json:"id" validate:"required,gt=0"`
		AutoDeploy uint8 `json:"autoDeploy" validate:"oneof=0 1"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if _, err := api.CheckProjectAccess(gp, reqData.ID, config.GetAllProjectList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}
	err := model.Project{
		ID:         reqData.ID,
		AutoDeploy: reqData.AutoDeploy,
	}.SetAutoDeploy()

	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	return response.JSON{}
}

// Remove removes the project
// @Summary Remove the project
// @Tags Project
// @Produce json
// @Param request body project.Remove.ReqData true "body params"
// @Success 200 {object} response.JSON
// @Router /project/remove [delete]
func (Project) Remove(gp *server.Goploy) server.Response {
	type ReqData struct {
		ID int64 `json:"id" validate:"required,gt=0"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	projectData, err := api.CheckProjectAccess(gp, reqData.ID, config.GetAllProjectList)
	if err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	srcPath := config.GetProjectPath(projectData.ID)
	if err := os.RemoveAll(srcPath); err != nil {
		return response.JSON{Code: response.Error, Message: "Delete folder fail, Detail: " + err.Error()}
	}

	if err := (model.Project{ID: reqData.ID}).RemoveRow(); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	return response.JSON{}
}

// UploadFile uploads a file to the project
// @Summary Upload a file to the project
// @Tags Project
// @Produce json
// @Param request query project.UploadFile.ReqData true "query params"
// @Param file formData file true "file"
// @Success 200 {object} response.JSON{data=project.UploadFile.RespData}
// @Router /project/uploadFile [post]
func (Project) UploadFile(gp *server.Goploy) server.Response {
	type ReqData struct {
		ProjectFileID int64  `schema:"projectFileId" validate:"gte=0"`
		ProjectID     int64  `schema:"projectId"  validate:"required,gt=0"`
		Filename      string `schema:"filename"  validate:"required"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if _, err := api.CheckProjectAccess(gp, reqData.ProjectID, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	filename := reqData.Filename
	if reqData.ProjectFileID != 0 {
		projectFileData, err := (model.ProjectFile{ID: reqData.ProjectFileID, NamespaceID: gp.Namespace.ID}).GetNamespaceData()
		if err != nil {
			return response.JSON{Code: response.Error, Message: err.Error()}
		}
		if projectFileData.ProjectID != reqData.ProjectID {
			return response.JSON{Code: response.Error, Message: "project file does not belong to project"}
		}
		// Replacements use the filename from the validated DB record, not the request.
		filename = projectFileData.Filename
	}

	filePath, normalizedFilename, err := pkg.ResolvePath(config.GetProjectFilePath(reqData.ProjectID), filename)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if isVCSMetadataPath(normalizedFilename) {
		return response.JSON{Code: response.IllegalParam, Message: "cannot manage VCS metadata files"}
	}
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	file, _, err := gp.Request.FormFile("file")
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if err := writeProjectFile(filePath, fileBytes, reqData.ProjectFileID != 0); err != nil {
		if os.IsExist(err) {
			return response.JSON{Code: response.Error, Message: "file already exists"}
		}
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if reqData.ProjectFileID == 0 {
		reqData.ProjectFileID, err = model.ProjectFile{
			Filename:  normalizedFilename,
			ProjectID: reqData.ProjectID,
		}.AddRow()
		if err != nil {
			_ = os.Remove(filePath)
		}
	}

	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	type RespData struct {
		ID int64 `json:"id"`
	}
	return response.JSON{
		Data: RespData{ID: reqData.ProjectFileID},
	}
}

// AddFile adds a file to the project
// @Summary Add a file to the project
// @Tags Project
// @Produce json
// @Param request body project.AddFile.ReqData true "body params"
// @Success 200 {object} response.JSON{data=project.AddFile.RespData}
// @Router /project/addFile [post]
func (Project) AddFile(gp *server.Goploy) server.Response {
	type ReqData struct {
		ProjectID int64  `json:"projectId" validate:"required,gt=0"`
		Content   string `json:"content" validate:"required"`
		Filename  string `json:"filename" validate:"required"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if _, err := api.CheckProjectAccess(gp, reqData.ProjectID, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	filePath, normalizedFilename, err := pkg.ResolvePath(config.GetProjectFilePath(reqData.ProjectID), reqData.Filename)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if isVCSMetadataPath(normalizedFilename) {
		return response.JSON{Code: response.IllegalParam, Message: "cannot manage VCS metadata files"}
	}
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if err := writeProjectFile(filePath, []byte(reqData.Content), false); err != nil {
		if os.IsExist(err) {
			return response.JSON{Code: response.Error, Message: "file already exists"}
		}
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	id, err := model.ProjectFile{
		ProjectID: reqData.ProjectID,
		Filename:  normalizedFilename,
	}.AddRow()

	if err != nil {
		_ = os.Remove(filePath)
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	type RespData struct {
		ID int64 `json:"id"`
	}
	return response.JSON{
		Data: RespData{ID: id},
	}
}

// EditFile edits the file to the project
// @Summary Edit the file to the project
// @Tags Project
// @Produce json
// @Param request body project.EditFile.ReqData true "body params"
// @Success 200 {object} response.JSON
// @Router /project/editFile [put]
func (Project) EditFile(gp *server.Goploy) server.Response {
	type ReqData struct {
		ID      int64  `json:"id" validate:"required,gt=0"`
		Content string `json:"content" validate:"required"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	projectFileData, err := model.ProjectFile{ID: reqData.ID, NamespaceID: gp.Namespace.ID}.GetNamespaceData()
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if _, err := api.CheckProjectAccess(gp, projectFileData.ProjectID, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	filePath, normalizedFilename, err := pkg.ResolvePath(config.GetProjectFilePath(projectFileData.ProjectID), projectFileData.Filename)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if isVCSMetadataPath(normalizedFilename) {
		return response.JSON{Code: response.IllegalParam, Message: "cannot manage VCS metadata files"}
	}
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if err := writeProjectFile(filePath, []byte(reqData.Content), true); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	return response.JSON{}
}

// RemoveFile removes the file from the project
// @Summary Remove the file from the project
// @Tags Project
// @Produce json
// @Param request body project.RemoveFile.ReqData true "body params"
// @Success 200 {object} response.JSON
// @Router /project/removeFile [delete]
func (Project) RemoveFile(gp *server.Goploy) server.Response {
	type ReqData struct {
		ProjectFileID int64 `json:"projectFileId" validate:"required,gt=0"`
	}

	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	projectFileData, err := model.ProjectFile{ID: reqData.ProjectFileID, NamespaceID: gp.Namespace.ID}.GetNamespaceData()
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if _, err := api.CheckProjectAccess(gp, projectFileData.ProjectID, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	filePath, _, err := pkg.ResolvePath(config.GetProjectFilePath(projectFileData.ProjectID), projectFileData.Filename)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if err := os.Remove(filePath); err != nil {
		if !os.IsNotExist(err) {
			return response.JSON{Code: response.Error, Message: "Delete file fail, Detail: " + err.Error()}
		}
	}

	if err := (model.ProjectFile{ID: reqData.ProjectFileID}).DeleteRow(); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	return response.JSON{}
}

// GetReviewList lists all reviews in the project
// @Summary List all reviews in the project
// @Tags Project
// @Produce json
// @Param request query project.GetReviewList.ReqData true "query params"
// @Success 200 {object} response.JSON{data=project.GetReviewList.RespData}
// @Router /project/getReviewList [get]
func (Project) GetReviewList(gp *server.Goploy) server.Response {
	type ReqData struct {
		ID int64 `schema:"id" validate:"required,gt=0"`
		model.Pagination
	}

	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if _, err := api.CheckProjectAccess(gp, reqData.ID, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	ProjectReviews, pagination, err := model.ProjectReview{ProjectID: reqData.ID}.GetListByProjectID(reqData.Pagination)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	type RespData struct {
		ProjectReviews model.ProjectReviews `json:"list"`
		Pagination     model.Pagination     `json:"pagination"`
	}
	return response.JSON{
		Data: RespData{ProjectReviews: ProjectReviews, Pagination: pagination},
	}
}

// GetTaskList lists all tasks in the project
// @Summary List all tasks in the project
// @Tags Project
// @Produce json
// @Param request query project.GetTaskList.ReqData true "query params"
// @Success 200 {object} response.JSON{data=project.GetTaskList.RespData}
// @Router /project/getTaskList [get]
func (Project) GetTaskList(gp *server.Goploy) server.Response {
	type ReqData struct {
		ID int64 `schema:"id" validate:"required,gt=0"`
		model.Pagination
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if _, err := api.CheckProjectAccess(gp, reqData.ID, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	projectTaskList, pagination, err := model.ProjectTask{ProjectID: reqData.ID}.GetListByProjectID(reqData.Pagination)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	type RespData struct {
		ProjectTasks model.ProjectTasks `json:"list"`
		Pagination   model.Pagination   `json:"pagination"`
	}
	return response.JSON{
		Data: RespData{ProjectTasks: projectTaskList, Pagination: pagination},
	}
}

// AddTask adds a task to the project
// @Summary Add a task to the project
// @Tags Project
// @Produce json
// @Param request body project.AddTask.ReqData true "body params"
// @Success 200 {object} response.JSON{data=project.AddTask.RespData}
// @Router /project/addTask [post]
func (Project) AddTask(gp *server.Goploy) server.Response {
	type ReqData struct {
		ProjectID int64  `json:"projectId" validate:"required,gt=0"`
		Branch    string `json:"branch" validate:"required"`
		Commit    string `json:"commit" validate:"required"`
		Date      string `json:"date" validate:"required"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if _, err := api.CheckProjectAccess(gp, reqData.ProjectID, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	id, err := model.ProjectTask{
		ProjectID: reqData.ProjectID,
		CommitID:  reqData.Commit,
		Branch:    reqData.Branch,
		Date:      reqData.Date,
		Creator:   gp.UserInfo.Name,
		CreatorID: gp.UserInfo.ID,
	}.AddRow()

	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	type RespData struct {
		ID int64 `json:"id"`
	}
	return response.JSON{
		Data: RespData{ID: id},
	}
}

// RemoveTask removes the task from the project
// @Summary Remove the task from the project
// @Tags Project
// @Produce json
// @Param request body project.RemoveTask.ReqData true "body params"
// @Success 200 {object} response.JSON
// @Router /project/removeTask [delete]
func (Project) RemoveTask(gp *server.Goploy) server.Response {
	type ReqData struct {
		ID int64 `json:"id" validate:"required,gt=0"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	projectTaskData, err := (model.ProjectTask{ID: reqData.ID, NamespaceID: gp.Namespace.ID}).GetNamespaceData()
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if _, err := api.CheckProjectAccess(gp, projectTaskData.ProjectID, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	if err := (model.ProjectTask{ID: reqData.ID}).RemoveRow(); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	return response.JSON{}
}

// GetProcessList lists all processes in the project
// @Summary List all processes in the project
// @Tags Project
// @Produce json
// @Param request query project.GetProcessList.ReqData true "query params"
// @Success 200 {object} response.JSON{data=project.GetProcessList.RespData}
// @Router /project/getProcessList [get]
func (Project) GetProcessList(gp *server.Goploy) server.Response {
	type ReqData struct {
		ProjectID int64 `schema:"projectId" validate:"required,gt=0"`
		model.Pagination
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if _, err := api.CheckProjectAccess(gp, reqData.ProjectID, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	list, err := model.ProjectProcess{ProjectID: reqData.ProjectID}.GetListByProjectID(reqData.Page, reqData.Rows)
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	type RespData struct {
		List model.ProjectProcesses `json:"list"`
	}
	return response.JSON{
		Data: RespData{List: list},
	}
}

// AddProcess adds a process to the project
// @Summary Add process to the project
// @Tags Project
// @Produce json
// @Param request body project.AddProcess.ReqData true "body params"
// @Success 200 {object} response.JSON{data=project.AddProcess.RespData}
// @Router /project/addProcess [post]
func (Project) AddProcess(gp *server.Goploy) server.Response {
	type ReqData struct {
		ProjectID int64  `json:"projectId" validate:"required,gt=0"`
		Name      string `json:"name" validate:"required"`
		Status    string `json:"status"`
		Start     string `json:"start"`
		Stop      string `json:"stop"`
		Restart   string `json:"restart"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	if _, err := api.CheckProjectAccess(gp, reqData.ProjectID, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	id, err := model.ProjectProcess{
		ProjectID: reqData.ProjectID,
		Name:      reqData.Name,
		Status:    reqData.Status,
		Start:     reqData.Start,
		Stop:      reqData.Stop,
		Restart:   reqData.Restart,
	}.AddRow()

	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	type RespData struct {
		ID int64 `json:"id"`
	}
	return response.JSON{
		Data: RespData{ID: id},
	}
}

// EditProcess edits the process in the project
// @Summary Edit the process in the project
// @Tags Project
// @Produce json
// @Param request body project.EditProcess.ReqData true "body params"
// @Success 200 {object} response.JSON
// @Router /project/editProcess [post]
func (Project) EditProcess(gp *server.Goploy) server.Response {
	type ReqData struct {
		ID      int64  `json:"id" validate:"required,gt=0"`
		Name    string `json:"name" validate:"required"`
		Status  string `json:"status"`
		Start   string `json:"start"`
		Stop    string `json:"stop"`
		Restart string `json:"restart"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	projectProcessData, err := (model.ProjectProcess{ID: reqData.ID, NamespaceID: gp.Namespace.ID}).GetNamespaceData()
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if _, err := api.CheckProjectAccess(gp, projectProcessData.ProjectID, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	err = model.ProjectProcess{
		ID:      reqData.ID,
		Name:    reqData.Name,
		Status:  reqData.Status,
		Start:   reqData.Start,
		Stop:    reqData.Stop,
		Restart: reqData.Restart,
	}.EditRow()

	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	return response.JSON{}
}

// DeleteProcess deletes the process from the project
// @Summary Delete the process from the project
// @Tags Project
// @Produce json
// @Param request body project.DeleteProcess.ReqData true "body params"
// @Success 200 {object} response.JSON
// @Router /project/deleteProcess [delete]
func (Project) DeleteProcess(gp *server.Goploy) server.Response {
	type ReqData struct {
		ID int64 `json:"id" validate:"required,gt=0"`
	}
	var reqData ReqData
	if err := gp.Decode(&reqData); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	projectProcessData, err := (model.ProjectProcess{ID: reqData.ID, NamespaceID: gp.Namespace.ID}).GetNamespaceData()
	if err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}
	if _, err := api.CheckProjectAccess(gp, projectProcessData.ProjectID, config.GetAllDeployList); err != nil {
		return response.JSON{Code: response.Deny, Message: "no permission"}
	}

	if err := (model.ProjectProcess{ID: reqData.ID}).DeleteRow(); err != nil {
		return response.JSON{Code: response.Error, Message: err.Error()}
	}

	return response.JSON{}
}

var allowedScriptModes = map[string]struct{}{
	"":           {},
	"sh":         {},
	"bash":       {},
	"zsh":        {},
	"php":        {},
	"python":     {},
	"python3":    {},
	"node":       {},
	"perl":       {},
	"ruby":       {},
	"cmd":        {},
	"powershell": {},
	"yaml":       {},
}

func verifyProjectScript(projectScript model.ProjectScript) error {
	for _, stage := range []struct {
		name string
		mode string
	}{
		{"After Pull", projectScript.AfterPull.Mode},
		{"After Deploy", projectScript.AfterDeploy.Mode},
		{"Deploy Finish", projectScript.DeployFinish.Mode},
	} {
		if _, ok := allowedScriptModes[stage.mode]; !ok {
			return fmt.Errorf("invalid %s script mode: %s", stage.name, stage.mode)
		}
	}

	var dockerScript docker.Script
	errStr := "unmarshal %s yaml script fail, please check it"

	if projectScript.AfterPull.Mode == "yaml" && projectScript.AfterPull.Content != "" {
		if err := yaml.Unmarshal([]byte(projectScript.AfterPull.Content), &dockerScript); err != nil {
			return fmt.Errorf(errStr, "After Pull")
		}
	}

	if projectScript.AfterDeploy.Mode == "yaml" && projectScript.AfterDeploy.Content != "" {
		if err := yaml.Unmarshal([]byte(projectScript.AfterDeploy.Content), &dockerScript); err != nil {
			return fmt.Errorf(errStr, "After Deploy")
		}
	}

	if projectScript.DeployFinish.Mode == "yaml" && projectScript.DeployFinish.Content != "" {
		if err := yaml.Unmarshal([]byte(projectScript.DeployFinish.Content), &dockerScript); err != nil {
			return fmt.Errorf(errStr, "Deploy Finish")
		}
	}

	return nil
}

func isVCSMetadataPath(normalizedPath string) bool {
	for _, seg := range strings.Split(normalizedPath, "/") {
		lower := strings.ToLower(seg)
		if lower == ".git" || lower == ".svn" {
			return true
		}
	}
	return false
}

// writeProjectFile writes content to filePath, replacing an existing file
// only when overwrite is set.
func writeProjectFile(filePath string, content []byte, overwrite bool) error {
	flags := os.O_WRONLY | os.O_CREATE
	if overwrite {
		flags |= os.O_TRUNC
	} else {
		flags |= os.O_EXCL
	}

	file, err := os.OpenFile(filePath, flags, 0644)
	if err != nil {
		return err
	}
	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}
