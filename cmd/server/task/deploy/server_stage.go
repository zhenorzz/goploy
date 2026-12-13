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
	"github.com/zhenorzz/goploy/internal/transmitter"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

func (gsync *Gsync) serverStage() error {
	ws.Send(ws.Data{
		Type:    ws.TypeProject,
		Message: deployMessage{ProjectID: gsync.Project.ID, ProjectName: gsync.Project.Name, State: Deploying, Message: "Sync"},
	})
	ch := make(chan syncMessage, len(gsync.ProjectServers))
	gsync.PublishTrace.Type = model.Deploy
	var serverSync = func(projectServer model.ProjectServer, index int) {
		project := gsync.Project
		publishTraceModel := gsync.PublishTrace
		publishTraceModel.InsertTime = time.Now().Format("20060102150405")
		// write after deploy script for rsync
		var dockerScript docker.Script
		scriptName := fmt.Sprintf("goploy-after-deploy-p%d-s%d.%s", project.ID, projectServer.ServerID, pkg.GetScriptExt(project.Script.AfterDeploy.Mode))
		scriptContent := ""
		if project.Script.AfterDeploy.Content != "" {
			var err error
			scriptContent, dockerScript, err = gsync.afterDeployScript(projectServer, index)
			if err != nil {
				setAfterDeployErrorTrace(&publishTraceModel, projectServer, project.Script.AfterDeploy.Content, err)
				if _, err := publishTraceModel.AddRow(); err != nil {
					log.Errorf(projectLogFormat, project.ID, err)
				}
				ch <- syncMessage{serverName: projectServer.Server.Name, projectID: project.ID, detail: err.Error(), state: model.ProjectFail}
				return
			}
			if project.Script.AfterDeploy.Mode == "yaml" {
				for stepIndex, step := range dockerScript.Steps {
					scriptName = fmt.Sprintf("goploy-after-deploy-p%d-s%d-y%d", project.ID, projectServer.ServerID, stepIndex)
					// delete the script
					step.Commands = append(step.Commands, fmt.Sprintf("rm -f %s", docker.GetDockerProjectScriptPath(project.ID, scriptName)))
					scriptContent = strings.Join(step.Commands, "\n")
					project.Script.AfterDeploy.ScriptNames = append(project.Script.AfterDeploy.ScriptNames, scriptName)
					_ = os.WriteFile(filepath.Join(config.GetProjectPath(project.ID), scriptName), []byte(scriptContent), 0755)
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

			for stepIndex, step := range dockerScript.Steps {
				publishTraceModel.Type = model.AfterDeploy
				publishTraceModel.InsertTime = time.Now().Format("20060102150405")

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
			publishTraceModel.InsertTime = time.Now().Format("20060102150405")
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

var simpleDeployValue = regexp.MustCompile(`^[\pL\pN_./+@-]*$`)

func setAfterDeployErrorTrace(trace *model.PublishTrace, server model.ProjectServer, script string, err error) {
	trace.Type = model.AfterDeploy
	ext, _ := json.Marshal(struct {
		ServerID   int64  `json:"serverId"`
		ServerName string `json:"serverName"`
		Script     string `json:"script"`
	}{server.ServerID, server.Server.Name, script})
	trace.Ext = string(ext)
	trace.Detail = err.Error()
	trace.State = model.Fail
}

func (gsync *Gsync) afterDeployScript(server model.ProjectServer, serial int) (string, docker.Script, error) {
	var pipeline docker.Script
	project := gsync.Project
	script := project.Script.AfterDeploy
	vars := gsync.CommitInfo.DeployVars()
	// Only expand new placeholders in the original template. Existing custom names win.
	for _, custom := range project.Script.CustomVariables {
		delete(vars, "${"+custom.Name+"}")
	}
	for key := range vars {
		if !strings.Contains(script.Content, key) {
			delete(vars, key)
		}
	}

	mode := script.Mode
	if mode == "" && server.Server.OS == model.ServerOSWindows {
		mode = "cmd"
	}
	shell := mode == "" || mode == "sh" || mode == "bash" || mode == "zsh" || mode == "yaml"
	if shell && len(vars) > 0 && strings.Contains(script.Content, "${PROJECT_BRANCH}") {
		vars["${PROJECT_BRANCH}"] = project.Branch
	}

	keys := make([]string, 0, len(vars))
	for key := range vars {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	// Bind special characters as shell data after all template and YAML parsing.
	content := script.Content
	var prefix string
	var quoted, ansiCQuoted, metadata []string
	for _, key := range keys {
		value := vars[key]
		needsBinding := !simpleDeployValue.MatchString(value) || (mode == "yaml" && strings.HasPrefix(value, "@"))
		if needsBinding {
			if !shell {
				return "", pipeline, fmt.Errorf("cannot safely substitute %s in %s mode", key, mode)
			}
			name := "_GOPLOY_" + key[2:len(key)-1]
			ref := "${" + name + "}"
			prefix += name + "=" + pkg.QuoteShellPath("linux", value) + "\n"
			quoted = append(quoted, ref, "'\""+ref+"\"'")
			ansiCQuoted = append(ansiCQuoted, ref, "'\""+ref+"\"$'")
			metadata = append(metadata, ref, value)
			value = ref
		}
		content = strings.ReplaceAll(content, key, value)
	}
	content = project.ReplaceVars(content)
	content = project.ReplaceCustomVars(content)
	content = server.ReplaceVars(content)
	content = strings.ReplaceAll(content, "${SERVER_TOTAL_NUMBER}", strconv.Itoa(len(gsync.ProjectServers)))
	content = strings.ReplaceAll(content, "${SERVER_SERIAL_NUMBER}", strconv.Itoa(serial))

	if mode == "yaml" {
		if err := yaml.Unmarshal([]byte(content), &pipeline); err != nil && len(vars) > 0 {
			return "", pipeline, fmt.Errorf("parse after deploy script: %w", err)
		}
	}
	if prefix == "" {
		return content, pipeline, nil
	}

	quotedRefs := strings.NewReplacer(quoted...)
	ansiCQuotedRefs := strings.NewReplacer(ansiCQuoted...)
	withRefs := func(command string) string {
		// Allow expansion inside single-quoted words like 'tag=${COMMIT_TAG}'.
		return prependShellPrefix(prefix, expandSingleQuotedRefs(command, quotedRefs, ansiCQuotedRefs))
	}
	if mode != "yaml" {
		return withRefs(content), pipeline, nil
	}

	// Restore literal values in YAML metadata outside the shell.
	refs := strings.NewReplacer(metadata...)
	for i := range pipeline.Steps {
		step := &pipeline.Steps[i]
		step.Commands = []string{withRefs(strings.Join(step.Commands, "\n"))}
		step.Name = refs.Replace(step.Name)
		step.Image = refs.Replace(step.Image)
		options := &step.ImageOptions
		options.Registry = refs.Replace(options.Registry)
		options.Username = refs.Replace(options.Username)
		options.Password = refs.Replace(options.Password)
		options.Dockerfile = refs.Replace(options.Dockerfile)
	}
	return content, pipeline, nil
}

func prependShellPrefix(prefix, script string) string {
	if strings.HasPrefix(script, "#!") {
		if idx := strings.IndexByte(script, '\n'); idx >= 0 {
			return script[:idx+1] + prefix + script[idx+1:]
		}
	}
	return prefix + script
}

type shellHeredoc struct {
	delim     string
	stripTabs bool
}

func isShellWordBoundary(b byte) bool {
	switch b {
	case ' ', '\t', '\r', '\n', ';', '&', '|', '(', ')', '<', '>':
		return true
	}
	return false
}

// expandSingleQuotedRefs rewrites internal _GOPLOY_ variable references inside
// single-quoted and ANSI-C quoted strings while ignoring shell comments,
// double-quoted strings, and heredoc bodies.
func expandSingleQuotedRefs(command string, quotedRefs, ansiCQuotedRefs *strings.Replacer) string {
	var out strings.Builder
	out.Grow(len(command))

	var pendingHeredocs []shellHeredoc
	atWordStart := true

	for i := 0; i < len(command); {
		c := command[i]

		if c == '\n' {
			out.WriteByte(c)
			i++
			atWordStart = true
			for len(pendingHeredocs) > 0 {
				hd := pendingHeredocs[0]
				pendingHeredocs = pendingHeredocs[1:]
				for i < len(command) {
					lineStart := i
					if nl := strings.IndexByte(command[i:], '\n'); nl >= 0 {
						i += nl + 1
					} else {
						i = len(command)
					}
					line := command[lineStart:i]
					out.WriteString(line)

					trimmed := strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
					if hd.stripTabs {
						trimmed = strings.TrimLeft(trimmed, "\t")
					}
					if trimmed == hd.delim {
						break
					}
				}
			}
			continue
		}

		// Shell comment starting at word boundary runs to end of line.
		if c == '#' && atWordStart {
			end := len(command)
			if nl := strings.IndexByte(command[i:], '\n'); nl >= 0 {
				end = i + nl
			}
			out.WriteString(command[i:end])
			i = end
			continue
		}

		// Backslash escape outside quotes.
		if c == '\\' {
			if i+1 < len(command) {
				out.WriteString(command[i : i+2])
				i += 2
			} else {
				out.WriteByte(c)
				i++
			}
			atWordStart = false
			continue
		}

		// Double-quoted string: keep verbatim so embedded apostrophes don't start single quotes.
		if c == '"' {
			start := i
			i++
			for i < len(command) {
				if command[i] == '\\' && i+1 < len(command) {
					i += 2
					continue
				}
				if command[i] == '"' {
					i++
					break
				}
				i++
			}
			out.WriteString(command[start:i])
			atWordStart = false
			continue
		}

		// ANSI-C quoted string $'...': supports backslash escapes.
		if c == '$' && i+1 < len(command) && command[i+1] == '\'' {
			start := i
			i += 2
			closed := false
			for i < len(command) {
				if command[i] == '\\' && i+1 < len(command) {
					i += 2
					continue
				}
				if command[i] == '\'' {
					closed = true
					break
				}
				i++
			}
			if closed {
				out.WriteString("$'")
				out.WriteString(ansiCQuotedRefs.Replace(command[start+2 : i]))
				out.WriteByte('\'')
				i++
			} else {
				out.WriteString(command[start:])
			}
			atWordStart = false
			continue
		}

		// Single-quoted string '...': expand internal _GOPLOY_ refs via quoted break-out.
		if c == '\'' {
			start := i
			if rel := strings.IndexByte(command[i+1:], '\''); rel >= 0 {
				closeIdx := i + 1 + rel
				out.WriteByte('\'')
				out.WriteString(quotedRefs.Replace(command[start+1 : closeIdx]))
				out.WriteByte('\'')
				i = closeIdx + 1
			} else {
				out.WriteString(command[start:])
				i = len(command)
			}
			atWordStart = false
			continue
		}

		// Here-string <<< is not a heredoc; consume all three '<' so the trailing "<<" isn't re-matched.
		if c == '<' && i+2 < len(command) && command[i+1] == '<' && command[i+2] == '<' {
			out.WriteString("<<<")
			i += 3
			atWordStart = true
			continue
		}

		// Heredoc operator << or <<-.
		if c == '<' && i+1 < len(command) && command[i+1] == '<' {
			start := i
			i += 2
			stripTabs := false
			if i < len(command) && command[i] == '-' {
				stripTabs = true
				i++
			}
			for i < len(command) && (command[i] == ' ' || command[i] == '\t') {
				i++
			}
			var delim strings.Builder
			for i < len(command) && !isShellWordBoundary(command[i]) {
				switch command[i] {
				case '\\':
					if i+1 < len(command) {
						delim.WriteByte(command[i+1])
						i += 2
					} else {
						i++
					}
				case '\'':
					i++
					for i < len(command) && command[i] != '\'' {
						delim.WriteByte(command[i])
						i++
					}
					if i < len(command) {
						i++
					}
				case '"':
					i++
					for i < len(command) && command[i] != '"' {
						if command[i] == '\\' && i+1 < len(command) {
							delim.WriteByte(command[i+1])
							i += 2
							continue
						}
						delim.WriteByte(command[i])
						i++
					}
					if i < len(command) {
						i++
					}
				default:
					delim.WriteByte(command[i])
					i++
				}
			}
			out.WriteString(command[start:i])
			if delim.Len() > 0 {
				pendingHeredocs = append(pendingHeredocs, shellHeredoc{
					delim:     delim.String(),
					stripTabs: stripTabs,
				})
			}
			atWordStart = true
			continue
		}

		out.WriteByte(c)
		atWordStart = isShellWordBoundary(c)
		i++
	}

	return out.String()
}
