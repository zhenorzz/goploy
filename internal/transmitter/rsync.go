// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package transmitter

import (
	"github.com/zhenorzz/goploy/config"
	"github.com/zhenorzz/goploy/internal/model"
	"github.com/zhenorzz/goploy/internal/pkg"
	"os"
	"os/exec"
	"path"
	"strings"
)

type rsyncTransmitter struct {
	Project       model.Project
	ProjectServer model.ProjectServer
}

func (rt rsyncTransmitter) args() []string {
	project := rt.Project
	projectServer := rt.ProjectServer
	remoteMachine := projectServer.Server.Owner + "@" + projectServer.Server.IP
	destDir := project.Path
	if len(project.SymlinkPath) != 0 {
		destDir = path.Join(project.SymlinkPath, project.LastPublishToken)
	}
	srcPath := config.GetProjectPath(project.ID) + "/"
	// rsync path can not contain colon
	// windows like C:\
	if strings.Contains(srcPath, ":\\") {
		srcPath = "/cygdrive/" + strings.Replace(srcPath, ":\\", "/", 1)
	}

	rsyncOption, _ := pkg.ParseCommandLine(projectServer.ReplaceVars(project.ReplaceVars(project.TransferOption)))
	var includes []string
	for _, scriptName := range project.Script.AfterDeploy.ScriptNames {
		includes = append(includes, "--include", scriptName)
	}

	rsyncOption = append(includes, rsyncOption...)
	rsyncOption = append(rsyncOption, "-e", projectServer.ToSSHOption())

	if projectServer.Server.OS == model.ServerOSLinux {
		rsyncOption = append(rsyncOption, "--rsync-path=mkdir -p "+pkg.QuoteShellPath("linux", destDir)+" && rsync")
	}

	destPath := remoteMachine + ":" + destDir
	rsyncOption = append(rsyncOption, srcPath, destPath)
	return rsyncOption
}

func (rt rsyncTransmitter) String() string {
	return exec.Command("rsync", rt.args()...).String()
}

func (rt rsyncTransmitter) Exec() (string, error) {
	// example
	// rsync -rtv -e "ssh -o StrictHostKeyChecking=no -p 22 -i C:\Users\Administrator\.ssh\id_rsa" --rsync-path="mkdir -p /data/www/test && rsync" ./main.go root@127.0.0.1:/tmp/test/
	cmd := exec.Command("rsync", rt.args()...)
	if rt.ProjectServer.Server.Password != "" || rt.ProjectServer.Server.JumpPassword != "" {
		env := os.Environ()
		if rt.ProjectServer.Server.Password != "" {
			env = append(env, "SSHPASS="+rt.ProjectServer.Server.Password)
		}
		if rt.ProjectServer.Server.JumpPassword != "" {
			env = append(env, "GOPLOY_JUMP_SSHPASS="+rt.ProjectServer.Server.JumpPassword)
		}
		cmd.Env = env
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		return string(output), err
	} else {
		return string(output), nil
	}
}
