package deploy

import (
	"encoding/json"
	"errors"
	"fmt"
	log "github.com/sirupsen/logrus"
	"github.com/zhenorzz/goploy/cmd/server/ws"
	"github.com/zhenorzz/goploy/config"
	"github.com/zhenorzz/goploy/internal/model"
	"github.com/zhenorzz/goploy/internal/pipeline/docker"
	"github.com/zhenorzz/goploy/internal/pkg"
	"github.com/zhenorzz/goploy/internal/pkg/cmd"
	"github.com/zhenorzz/goploy/internal/repo"
	"github.com/zhenorzz/goploy/internal/transmitter"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func (gsync *Gsync) serverStage() error {
	ws.Send(ws.Data{
		Type:    ws.TypeProject,
		Message: deployMessage{NamespaceID: gsync.Project.NamespaceID, ProjectID: gsync.Project.ID, ProjectName: gsync.Project.Name, State: Deploying, Message: "Sync"},
	})
	ch := make(chan syncMessage, len(gsync.ProjectServers))
	gsync.PublishTrace.Type = model.Deploy
	var serverSync = func(projectServer model.ProjectServer, index int) {
		project := gsync.Project
		publishTraceModel := gsync.PublishTrace
		publishTraceModel.InsertTime = time.Now().Format(time.DateTime)
		// write after deploy script for rsync
		var dockerScript docker.Script
		scriptName := fmt.Sprintf("goploy-after-deploy-p%d-s%d.%s", project.ID, projectServer.ServerID, pkg.GetScriptExt(project.Script.AfterDeploy.Mode))
		scriptContent := ""
		if project.Script.AfterDeploy.Content != "" {
			scriptContent = RenderAfterDeployScript(project, gsync.CommitInfo, projectServer, len(gsync.ProjectServers), index)

			if project.Script.AfterDeploy.Mode == "yaml" {
				if err := yaml.Unmarshal([]byte(scriptContent), &dockerScript); err != nil {
					log.Error(fmt.Sprintf("projectID: %d parse afterDeploy yaml err: %s", project.ID, err))
					publishTraceModel.Detail = fmt.Sprintf("parse yaml script err: %s", err)
					publishTraceModel.State = model.Fail
					if _, addErr := publishTraceModel.AddRow(); addErr != nil {
						log.Errorf(projectLogFormat, project.ID, addErr)
					}
					ch <- syncMessage{
						serverName: projectServer.Server.Name,
						projectID:  project.ID,
						detail:     fmt.Sprintf("parse yaml script err: %s", err),
						state:      model.ProjectFail,
					}
					return
				}

				for stepIndex, step := range dockerScript.Steps {
					scriptName = fmt.Sprintf("goploy-after-deploy-p%d-s%d-y%d", project.ID, projectServer.ServerID, stepIndex)
					execScript := docker.BuildStepScript(step.Commands, docker.GetDockerProjectScriptPath(project.ID, scriptName))
					project.Script.AfterDeploy.ScriptNames = append(project.Script.AfterDeploy.ScriptNames, scriptName)
					_ = os.WriteFile(filepath.Join(config.GetProjectPath(project.ID), scriptName), []byte(execScript), 0755)
				}
			} else {
				project.Script.AfterDeploy.ScriptNames = append(project.Script.AfterDeploy.ScriptNames, scriptName)
				_ = os.WriteFile(filepath.Join(config.GetProjectPath(project.ID), scriptName), []byte(scriptContent), 0755)
			}
		}

		transmitterEntity := transmitter.New(project, projectServer)
		logCmd := transmitterEntity.String()
		log.Trace("projectID: " + strconv.FormatInt(project.ID, 10) + " " + logCmd)
		ext, _ := json.Marshal(struct {
			ServerID   int64  `json:"serverId"`
			ServerName string `json:"serverName"`
			Command    string `json:"command"`
		}{projectServer.ServerID, projectServer.Server.Name, logCmd})
		publishTraceModel.Ext = string(ext)

		if transmitterOutput, err := transmitterEntity.Exec(); err != nil {
			log.Error(fmt.Sprintf("projectID: %d transmit exec err: %s, output: %s", project.ID, err, transmitterOutput))
			publishTraceModel.Detail = fmt.Sprintf("err: %s\noutput: %s", err, transmitterOutput)
			publishTraceModel.State = model.Fail
			if _, err := publishTraceModel.AddRow(); err != nil {
				log.Errorf(projectLogFormat, project.ID, err)
			}

			ch <- syncMessage{
				serverName: projectServer.Server.Name,
				projectID:  project.ID,
				detail:     err.Error(),
				state:      model.ProjectFail,
			}
			return
		} else {
			publishTraceModel.Detail = transmitterOutput
			publishTraceModel.State = model.Success
			if _, err := publishTraceModel.AddRow(); err != nil {
				log.Errorf(projectLogFormat, project.ID, err)
			}
		}

		if project.Script.AfterDeploy.Mode == "yaml" && len(dockerScript.Steps) > 0 {
			dockerConfig := docker.Config{
				ProjectID:   project.ID,
				ProjectPath: project.Path,
				Server:      projectServer.Server,
			}

			if err := dockerConfig.Setup(); err != nil {
				log.Error(fmt.Sprintf("projectID: %d err: %s", project.ID, err))
				publishTraceModel.Detail = err.Error()
				publishTraceModel.State = model.Fail
				if _, err := publishTraceModel.AddRow(); err != nil {
					log.Errorf(projectLogFormat, project.ID, err)
				}
				ch <- syncMessage{
					serverName: projectServer.Server.Name,
					projectID:  project.ID,
					detail:     err.Error(),
					state:      model.ProjectFail,
				}
				return
			}
			defer dockerConfig.Close()

			for stepIndex, step := range dockerScript.Steps {
				publishTraceModel.Type = model.AfterDeploy
				publishTraceModel.InsertTime = time.Now().Format(time.DateTime)

				step.ScriptName = fmt.Sprintf("goploy-after-deploy-p%d-s%d-y%d", project.ID, projectServer.ServerID, stepIndex)
				dockerOutput, dockerErr := dockerConfig.Run(step)

				scriptContent = strings.Join(step.Commands, "\n")
				ext, _ = json.Marshal(struct {
					ServerID   int64  `json:"serverId"`
					ServerName string `json:"serverName"`
					Script     string `json:"script"`
					Step       string `json:"step"`
				}{projectServer.ServerID, projectServer.Server.Name, scriptContent, step.Name})
				publishTraceModel.Ext = string(ext)

				scriptFullName := filepath.Join(config.GetProjectPath(project.ID), step.ScriptName)
				_ = os.Remove(scriptFullName)

				if dockerErr != nil {
					log.Error(fmt.Sprintf("projectID: %d run docker script err: %s", project.ID, dockerErr))
					publishTraceModel.Detail = fmt.Sprintf("err: %s\noutput: %s", dockerErr, dockerOutput)
					publishTraceModel.State = model.Fail
					if _, err := publishTraceModel.AddRow(); err != nil {
						log.Errorf(projectLogFormat, project.ID, err)
					}
					ch <- syncMessage{
						serverName: projectServer.Server.Name,
						projectID:  project.ID,
						detail:     fmt.Sprintf("err: %s\noutput: %s", dockerErr, dockerOutput),
						state:      model.ProjectFail,
					}
					return
				} else {
					publishTraceModel.Detail = dockerOutput
					publishTraceModel.State = model.Success
					if _, err := publishTraceModel.AddRow(); err != nil {
						log.Error("projectID: " + strconv.FormatInt(project.ID, 10) + " " + err.Error())
					}
				}
			}
		} else {
			var afterDeployCommands []string
			cmdEntity := cmd.New(projectServer.Server.OS)
			if len(project.SymlinkPath) != 0 {
				destDir := cmd.Join(project.SymlinkPath, project.LastPublishToken)
				afterDeployCommands = append(afterDeployCommands, cmdEntity.Symlink(destDir, project.Path))
			}

			if project.Script.AfterDeploy.Content != "" {
				afterDeployScriptPath := cmd.Join(project.Path, scriptName)
				afterDeployCommands = append(afterDeployCommands, cmdEntity.Script(project.Script.AfterDeploy.Mode, afterDeployScriptPath))
				afterDeployCommands = append(afterDeployCommands, cmdEntity.Remove(afterDeployScriptPath))
			}

			// no symlink and deploy script
			if len(afterDeployCommands) == 0 {
				ch <- syncMessage{
					serverName: projectServer.Server.Name,
					projectID:  project.ID,
					state:      model.ProjectSuccess,
				}
				return
			}
			completeAfterDeployCmd := strings.Join(afterDeployCommands, "&&")
			publishTraceModel.Type = model.AfterDeploy
			publishTraceModel.InsertTime = time.Now().Format(time.DateTime)
			ext, _ = json.Marshal(struct {
				ServerID   int64  `json:"serverId"`
				ServerName string `json:"serverName"`
				Script     string `json:"script"`
			}{projectServer.ServerID, projectServer.Server.Name, scriptContent})
			publishTraceModel.Ext = string(ext)

			client, err := projectServer.ToSSHConfig().Dial()
			if err != nil {
				log.Error(err.Error())
				publishTraceModel.Detail = err.Error()
				publishTraceModel.State = model.Fail
				if _, err := publishTraceModel.AddRow(); err != nil {
					log.Errorf(projectLogFormat, project.ID, err)
				}
				ch <- syncMessage{
					serverName: projectServer.Server.Name,
					projectID:  project.ID,
					detail:     err.Error(),
					state:      model.ProjectFail,
				}
				return
			}
			defer client.Close()

			session, sessionErr := client.NewSession()
			if sessionErr != nil {
				log.Error(sessionErr.Error())
				publishTraceModel.Detail = sessionErr.Error()
				publishTraceModel.State = model.Fail
				if _, err := publishTraceModel.AddRow(); err != nil {
					log.Errorf(projectLogFormat, project.ID, err)
				}
				ch <- syncMessage{
					serverName: projectServer.Server.Name,
					projectID:  project.ID,
					detail:     sessionErr.Error(),
					state:      model.ProjectFail,
				}
				return
			}
			defer session.Close()

			log.Trace(fmt.Sprintf("projectID: %d ssh exec: %s", project.ID, completeAfterDeployCmd))

			output, err := session.CombinedOutput(completeAfterDeployCmd)
			if err != nil {
				log.Error(fmt.Sprintf("projectID: %d ssh exec err: %s, output: %s", project.ID, err, output))
				publishTraceModel.Detail = fmt.Sprintf("err: %s\noutput: %s", err, output)
				publishTraceModel.State = model.Fail
				if _, err := publishTraceModel.AddRow(); err != nil {
					log.Errorf(projectLogFormat, project.ID, err)
				}
				ch <- syncMessage{
					serverName: projectServer.Server.Name,
					projectID:  project.ID,
					detail:     fmt.Sprintf("%s\noutput: %s", err.Error(), output),
					state:      model.ProjectFail,
				}
				return
			}

			publishTraceModel.Detail = string(output)
			publishTraceModel.State = model.Success
			if _, err := publishTraceModel.AddRow(); err != nil {
				log.Error("projectID: " + strconv.FormatInt(project.ID, 10) + " " + err.Error())
			}
		}

		ch <- syncMessage{
			serverName: projectServer.Server.Name,
			projectID:  project.ID,
			state:      model.ProjectSuccess,
		}
	}

	for index, projectServer := range gsync.ProjectServers {
		if gsync.Project.DeployServerMode == "serial" {
			serverSync(projectServer, index+1)
		} else {
			go serverSync(projectServer, 0)
		}
	}

	message := ""
	for i := 0; i < len(gsync.ProjectServers); i++ {
		msg := <-ch
		if msg.state == model.ProjectFail {
			message += msg.serverName + " error message: " + msg.detail + ", "
		}
	}
	message = strings.TrimRight(message, ", ")
	close(ch)

	if message != "" {
		return errors.New(message)
	}
	return nil
}

func RenderAfterDeployScript(project model.Project, commitInfo repo.CommitInfo, server model.ProjectServer, serverTotal, serverSerial int) string {
	content := project.Script.AfterDeploy.Content
	vars := commitInfo.Vars()
	// Existing custom variable names take precedence over the new commit placeholders.
	for _, custom := range project.Script.CustomVariables {
		delete(vars, "${"+custom.Name+"}")
	}
	if len(vars) > 0 {
		pairs := make([]string, 0, len(vars)*2)
		for key, value := range vars {
			pairs = append(pairs, key, value)
		}
		content = strings.NewReplacer(pairs...).Replace(content)
	}
	content = project.ReplaceVars(content)
	content = project.ReplaceCustomVars(content)
	content = server.ReplaceVars(content)
	content = strings.ReplaceAll(content, "${SERVER_TOTAL_NUMBER}", strconv.Itoa(serverTotal))
	content = strings.ReplaceAll(content, "${SERVER_SERIAL_NUMBER}", strconv.Itoa(serverSerial))
	return content
}
