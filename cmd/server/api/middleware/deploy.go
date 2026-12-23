// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	"github.com/zhenorzz/goploy/config"
	"github.com/zhenorzz/goploy/internal/model"
	"github.com/zhenorzz/goploy/internal/server"
)

func HasProjectPermission(gp *server.Goploy) error {
	type ReqData struct {
		ProjectID int64 `json:"projectId"`
	}
	var reqData ReqData
	if err := json.Unmarshal(gp.Body, &reqData); err != nil {
		return err
	}

	if _, ok := gp.Namespace.PermissionIDs[config.GetAllDeployList]; ok {
		if _, err := (model.Project{ID: reqData.ProjectID, NamespaceID: gp.Namespace.ID}).GetNamespaceData(); err != nil {
			return errors.New("no permission")
		}
		return nil
	}
	_, err := model.Project{ID: reqData.ProjectID, NamespaceID: gp.Namespace.ID, UserID: gp.UserInfo.ID}.GetUserProjectData()
	if err != nil {
		return errors.New("no permission")
	}
	return nil
}

func FilterEvent(gp *server.Goploy) error {
	secret := config.Toml.APP.WebhookSecret
	h := gp.Request.Header

	switch {
	case h.Get("X-GitHub-Event") == "push":
		if secret != "" {
			mac := hmac.New(sha256.New, []byte(secret))
			mac.Write(gp.Body)
			expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
			if !hmac.Equal([]byte(expected), []byte(strings.ToLower(h.Get("X-Hub-Signature-256")))) {
				return errors.New("invalid webhook signature")
			}
		}
		return nil
	case h.Get("X-Gitlab-Event") == "Push Hook":
		if secret != "" && subtle.ConstantTimeCompare([]byte(secret), []byte(h.Get("X-Gitlab-Token"))) != 1 {
			return errors.New("invalid webhook token")
		}
		return nil
	case h.Get("X-Gitee-Event") == "Push Hook":
		if secret != "" && subtle.ConstantTimeCompare([]byte(secret), []byte(h.Get("X-Gitee-Token"))) != 1 {
			return errors.New("invalid webhook token")
		}
		return nil
	case h.Get("X-SVN-Event") == "push":
		if secret != "" {
			token := h.Get("X-SVN-Token")
			if token == "" {
				token = h.Get("X-Goploy-Token")
			}
			if subtle.ConstantTimeCompare([]byte(secret), []byte(token)) != 1 {
				return errors.New("invalid webhook token")
			}
		}
		return nil
	case h.Get("X-Codeup-Event") == "Push Hook":
		if secret != "" {
			token := h.Get("X-Codeup-Token")
			if token == "" {
				token = h.Get("X-Goploy-Token")
			}
			if subtle.ConstantTimeCompare([]byte(secret), []byte(token)) != 1 {
				return errors.New("invalid webhook token")
			}
		}
		return nil
	default:
		return errors.New("only receive push event")
	}
}
