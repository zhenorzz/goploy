// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package repo

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	log "github.com/sirupsen/logrus"
	"github.com/zhenorzz/goploy/config"
	"github.com/zhenorzz/goploy/internal/model"
	"github.com/zhenorzz/goploy/internal/pkg"
	"os"
	"strconv"
	"strings"
	"time"
)

type SvnRepo struct{}

func (SvnRepo) CanRollback() bool {
	return true
}

// Ping -
func (SvnRepo) Ping(url string) error {
	if err := ValidateRepoURLSyntax(model.RepoSVN, url); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), repoProbeTimeout)
	defer cancel()
	svn := pkg.SVN{}
	if err := svn.LS(ctx, "--", url); err != nil {
		if ctx.Err() != nil {
			return err
		}
		return errors.New(svn.Err.String())
	}
	return nil
}

func (SvnRepo) create(projectID int64, url string) error {
	srcPath := config.GetProjectPath(projectID)
	if _, err := os.Stat(srcPath); err == nil {
		return nil
	}

	if err := os.RemoveAll(srcPath); err != nil {
		log.Trace("The project fail to remove, projectID:" + strconv.FormatInt(projectID, 10) + " ,error: " + err.Error())
		return err
	}
	if err := ValidateRepoURLSyntax(model.RepoSVN, url); err != nil {
		return err
	}
	svn := pkg.SVN{}
	if err := svn.Clone("--", url, srcPath); err != nil {
		log.Error("The project fail to initialize, projectID:" + strconv.FormatInt(projectID, 10) + " ,error: " + err.Error() + ", detail: " + svn.Err.String())
		return err
	}
	log.Trace("The project success to initialize, projectID:" + strconv.FormatInt(projectID, 10))
	return nil
}

func (svnRepo SvnRepo) Follow(projectID int64, target string, url string, _ string) error {
	if err := svnRepo.create(projectID, url); err != nil {
		return err
	}
	svn := pkg.SVN{Dir: config.GetProjectPath(projectID)}

	// the length of commit id is 40
	log.Trace("projectID:" + strconv.FormatInt(projectID, 10) + " svn up")
	if strings.HasPrefix(target, "r") {
		if err := svn.Pull("-r", target); err != nil {
			log.Error(err.Error() + ", detail: " + svn.Err.String())
			return errors.New(svn.Err.String())
		}
	} else {
		if err := svn.Pull(); err != nil {
			log.Error(err.Error() + ", detail: " + svn.Err.String())
			return errors.New(svn.Err.String())
		}
	}

	return nil
}

func (SvnRepo) RemoteBranchList(_ string) ([]string, error) {
	return []string{"master"}, nil
}

func (SvnRepo) BranchList(projectID int64) ([]string, error) {
	svn := pkg.SVN{Dir: config.GetProjectPath(projectID)}
	if err := svn.Pull(); err != nil {
		return []string{}, errors.New(err.Error() + " detail: " + svn.Err.String())
	}
	return []string{"master"}, nil
}

func (SvnRepo) CommitLog(projectID int64, rows int) ([]CommitInfo, error) {
	svn := pkg.SVN{Dir: config.GetProjectPath(projectID)}

	if err := svn.Log("-v", "--xml", "-l", strconv.Itoa(rows)); err != nil {
		return []CommitInfo{}, errors.New(svn.Err.String())
	}

	list := parseSVNLog(svn.Output.String())
	return list, nil
}

func (SvnRepo) BranchLog(projectID int64, _ string, rows int) ([]CommitInfo, error) {
	svn := pkg.SVN{Dir: config.GetProjectPath(projectID)}

	if err := svn.Log("-v", "--xml", "-l", strconv.Itoa(rows)); err != nil {
		return []CommitInfo{}, errors.New(svn.Err.String())
	}

	list := parseSVNLog(svn.Output.String())
	return list, nil
}

func (SvnRepo) TagLog(_ int64, _ int) ([]CommitInfo, error) {
	return []CommitInfo{}, nil
}

func parseSVNLog(rawCommitLog string) []CommitInfo {
	type path struct {
		Action   string `xml:"action,attr"`
		PropMods bool   `xml:"prop-mods,attr"`
		TextMods bool   `xml:"text-mods,attr"`
		Kind     string `xml:"kind,attr"`
		Path     string `xml:",chardata"`
	}

	type logEntry struct {
		Revision string `xml:"revision,attr"`
		Author   string `xml:"author"`
		Date     string `xml:"date"`
		Msg      string `xml:"msg"`
		Paths    []path `xml:"paths>path"`
	}

	logs := new(struct {
		XMLName  xml.Name   `xml:"log"`
		LogEntry []logEntry `xml:"logentry"`
	})
	err := xml.Unmarshal([]byte(rawCommitLog), logs)
	if err != nil {
		fmt.Printf("error: %v", err)
		return nil
	}

	var commitInfos []CommitInfo

	for _, entry := range logs.LogEntry {
		formatTime, err := time.Parse("2006-01-02T15:04:05.999999999Z", entry.Date)
		var timestamp int64
		if err == nil {
			timestamp = formatTime.Unix()
		}
		commitInfo := CommitInfo{
			Branch:    "master",
			Commit:    "r" + entry.Revision,
			Author:    entry.Author,
			Timestamp: timestamp,
			Message:   entry.Msg,
		}

		diff := "Changed paths:\n"

		for _, iPath := range entry.Paths {
			diff += iPath.Action + "\t" + iPath.Path
		}

		commitInfo.Diff = diff

		commitInfos = append(commitInfos, commitInfo)
	}

	return commitInfos
}
