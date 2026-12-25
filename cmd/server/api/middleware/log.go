// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package middleware

import (
	"encoding/json"
	"fmt"
	log "github.com/sirupsen/logrus"
	"github.com/zhenorzz/goploy/internal/model"
	"github.com/zhenorzz/goploy/internal/server"
	"github.com/zhenorzz/goploy/internal/server/response"
	"strconv"
	"strings"
	"time"
)

func AddLoginLog(gp *server.Goploy, resp server.Response) {
	respJson := resp.(response.JSON)
	account := ""
	if respJson.Code != response.IllegalParam {
		type ReqData struct {
			Account string `json:"account"`
		}
		var reqData ReqData
		_ = json.Unmarshal(gp.Body, &reqData)
		account = reqData.Account
	}

	err := model.LoginLog{
		Account:    account,
		RemoteAddr: gp.Request.RemoteAddr,
		UserAgent:  gp.Request.UserAgent(),
		Referer:    gp.Request.Referer(),
		Reason:     respJson.Message,
		LoginTime:  time.Now().Format(time.DateTime),
	}.AddRow()
	if err != nil {
		log.Error(err.Error())
	}
}

func redactSensitiveFields(v any) {
	switch val := v.(type) {
	case map[string]any:
		for k, item := range val {
			lower := strings.ToLower(k)
			if strings.Contains(lower, "password") || strings.Contains(lower, "pwd") || lower == "apikey" || lower == "secret" {
				if s, ok := item.(string); ok && s != "" {
					val[k] = "******"
				}
				continue
			}
			redactSensitiveFields(item)
		}
	case []any:
		for _, item := range val {
			redactSensitiveFields(item)
		}
	}
}

func redactJSONBody(body []byte) string {
	var parsed any
	if err := json.Unmarshal(body, &parsed); err != nil {
		return string(body)
	}
	redactSensitiveFields(parsed)
	redacted, err := json.Marshal(parsed)
	if err != nil {
		return string(body)
	}
	return string(redacted)
}

func AddOPLog(gp *server.Goploy, resp server.Response) {
	redactedBody := ""
	if len(gp.Body) > 2 {
		redactedBody = redactJSONBody(gp.Body)
	}
	requestData := ""
	if len(gp.URLQuery) > 0 && len(redactedBody) > 2 {
		requestData = "{" + redactedBody[1:len(redactedBody)-1] + ", \"_query\":\"" + gp.URLQuery.Encode() + "\"}"
	} else if len(gp.URLQuery) > 0 {
		requestData = "{\"_query\":\"" + gp.URLQuery.Encode() + "\"}"
	} else if len(redactedBody) > 2 {
		requestData = redactedBody
	}
	responseData := ""
	switch resp.(type) {
	case response.JSON:
		jsonBytes, err := json.Marshal(resp)
		if err == nil {
			responseData = string(jsonBytes)
		}
	}
	requestTime := ""
	if !gp.RequestTime.IsZero() {
		requestTime = gp.RequestTime.Format(time.DateTime)
	}
	err := model.OperationLog{
		NamespaceID:  gp.Namespace.ID,
		UserID:       gp.UserInfo.ID,
		Router:       gp.Request.Header.Get("Router"),
		API:          gp.Request.URL.Path,
		RequestTime:  requestTime,
		RequestData:  requestData,
		ResponseTime: time.Now().Format(time.DateTime),
		ResponseData: responseData,
	}.AddRow()
	if err != nil {
		log.Error(err.Error())
	}
}

func AddUploadLog(gp *server.Goploy, resp server.Response) {
	var serverID int64 = 0
	var path = ""
	respJson := resp.(response.JSON)
	if respJson.Code != response.IllegalParam {
		serverID, _ = strconv.ParseInt(gp.URLQuery.Get("id"), 10, 64)
		file, fileHandler, _ := gp.Request.FormFile("file")
		path = gp.URLQuery.Get("filePath") + "/" + fileHandler.Filename
		_ = file.Close()
	}

	err := model.SftpLog{
		NamespaceID: gp.Namespace.ID,
		UserID:      gp.UserInfo.ID,
		ServerID:    serverID,
		RemoteAddr:  gp.Request.RemoteAddr,
		UserAgent:   gp.Request.UserAgent(),
		Type:        model.SftpLogTypeUpload,
		Path:        path,
		Reason:      respJson.Message,
	}.AddRow()
	if err != nil {
		log.Error(err.Error())
	}
}

func AddEditLog(gp *server.Goploy, resp server.Response) {
	var serverID int64 = 0
	var path = ""
	respJson := resp.(response.JSON)
	if respJson.Code != response.IllegalParam {
		type ReqData struct {
			ServerID    int64  `json:"serverId"`
			File        string `json:"file"`
			NewName     string `json:"newName"`
			CurrentName string `json:"currentName"`
		}
		var reqData ReqData
		_ = json.Unmarshal(gp.Body, &reqData)
		serverID = reqData.ServerID
		path = reqData.File
	}

	err := model.SftpLog{
		NamespaceID: gp.Namespace.ID,
		UserID:      gp.UserInfo.ID,
		ServerID:    serverID,
		RemoteAddr:  gp.Request.RemoteAddr,
		UserAgent:   gp.Request.UserAgent(),
		Type:        model.SftpLogTypeEdit,
		Path:        path,
		Reason:      respJson.Message,
	}.AddRow()
	if err != nil {
		log.Error(err.Error())
	}
}

func AddCopyLog(gp *server.Goploy, resp server.Response) {
	var serverID int64 = 0
	var dir = ""
	var srcName = ""
	var dstName = ""
	respJson := resp.(response.JSON)
	if respJson.Code != response.IllegalParam {
		type ReqData struct {
			ServerID int64  `json:"serverId"`
			Dir      string `json:"dir"`
			SrcName  string `json:"srcName"`
			DstName  string `json:"dstName"`
		}
		var reqData ReqData
		_ = json.Unmarshal(gp.Body, &reqData)
		serverID = reqData.ServerID
		dir = reqData.Dir
		srcName = reqData.SrcName
		dstName = reqData.DstName
	}

	err := model.SftpLog{
		NamespaceID: gp.Namespace.ID,
		UserID:      gp.UserInfo.ID,
		ServerID:    serverID,
		RemoteAddr:  gp.Request.RemoteAddr,
		UserAgent:   gp.Request.UserAgent(),
		Type:        model.SftpLogTypeCopy,
		Path:        fmt.Sprintf("%s/%s->%s", dir, srcName, dstName),
		Reason:      respJson.Message,
	}.AddRow()
	if err != nil {
		log.Error(err.Error())
	}
}

func AddRenameLog(gp *server.Goploy, resp server.Response) {
	var serverID int64 = 0
	var dir = ""
	var currentName = ""
	var newName = ""
	respJson := resp.(response.JSON)
	if respJson.Code != response.IllegalParam {
		type ReqData struct {
			ServerID    int64  `json:"serverId"`
			Dir         string `json:"dir"`
			NewName     string `json:"newName"`
			CurrentName string `json:"currentName"`
		}
		var reqData ReqData
		_ = json.Unmarshal(gp.Body, &reqData)
		serverID = reqData.ServerID
		dir = reqData.Dir
		currentName = reqData.CurrentName
		newName = reqData.NewName
	}

	err := model.SftpLog{
		NamespaceID: gp.Namespace.ID,
		UserID:      gp.UserInfo.ID,
		ServerID:    serverID,
		RemoteAddr:  gp.Request.RemoteAddr,
		UserAgent:   gp.Request.UserAgent(),
		Type:        model.SftpLogTypeRename,
		Path:        fmt.Sprintf("%s/%s->%s", dir, currentName, newName),
		Reason:      respJson.Message,
	}.AddRow()
	if err != nil {
		log.Error(err.Error())
	}
}

func AddDeleteLog(gp *server.Goploy, resp server.Response) {
	var serverID int64 = 0
	var path = ""
	respJson := resp.(response.JSON)
	if respJson.Code != response.IllegalParam {
		type ReqData struct {
			ServerID int64  `json:"account"`
			File     string `json:"file"`
		}
		var reqData ReqData
		_ = json.Unmarshal(gp.Body, &reqData)
		serverID = reqData.ServerID
		path = reqData.File
	}

	err := model.SftpLog{
		NamespaceID: gp.Namespace.ID,
		UserID:      gp.UserInfo.ID,
		ServerID:    serverID,
		RemoteAddr:  gp.Request.RemoteAddr,
		UserAgent:   gp.Request.UserAgent(),
		Type:        model.SftpLogTypeDelete,
		Path:        path,
		Reason:      respJson.Message,
	}.AddRow()
	if err != nil {
		log.Error(err.Error())
	}
}

func AddDownloadLog(gp *server.Goploy, resp server.Response) {
	msg := ""
	path := ""
	var serverID int64 = 0
	switch resp := resp.(type) {
	case response.JSON:
		if resp.Code != response.IllegalParam {
			msg = resp.Message
			serverID, _ = strconv.ParseInt(gp.URLQuery.Get("id"), 10, 64)
		}
	case response.SftpFile:
		path = resp.Filename
	}

	err := model.SftpLog{
		NamespaceID: gp.Namespace.ID,
		UserID:      gp.UserInfo.ID,
		ServerID:    serverID,
		RemoteAddr:  gp.Request.RemoteAddr,
		UserAgent:   gp.Request.UserAgent(),
		Type:        model.SftpLogTypeDownload,
		Path:        path,
		Reason:      msg,
	}.AddRow()
	if err != nil {
		log.Error(err.Error())
	}
}

func AddPreviewLog(gp *server.Goploy, resp server.Response) {
	msg := ""
	path := ""
	var serverID int64 = 0
	switch resp := resp.(type) {
	case response.JSON:
		if resp.Code != response.IllegalParam {
			msg = resp.Message
			serverID, _ = strconv.ParseInt(gp.URLQuery.Get("id"), 10, 64)
		}
	case response.SftpFile:
		path = resp.Filename
	}

	err := model.SftpLog{
		NamespaceID: gp.Namespace.ID,
		UserID:      gp.UserInfo.ID,
		ServerID:    serverID,
		RemoteAddr:  gp.Request.RemoteAddr,
		UserAgent:   gp.Request.UserAgent(),
		Type:        model.SftpLogTypePreview,
		Path:        path,
		Reason:      msg,
	}.AddRow()
	if err != nil {
		log.Error(err.Error())
	}
}
