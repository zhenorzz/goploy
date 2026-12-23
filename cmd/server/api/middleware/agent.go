// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"github.com/zhenorzz/goploy/config"
	"github.com/zhenorzz/goploy/internal/server"
	"strconv"
	"time"
)

func CheckSign(gp *server.Goploy) error {
	sign := gp.URLQuery.Get("sign")
	if sign == "" {
		return errors.New("sign missing")
	}

	timestampStr := gp.URLQuery.Get("timestamp")
	if timestampStr == "" {
		return errors.New("timestamp missing")
	}

	timestamp, err := strconv.ParseInt(timestampStr, 10, 64)
	if err != nil {
		return errors.New("parse timestamp error")
	}

	currentTimestamp := time.Now().Unix()
	if currentTimestamp > timestamp+30 || timestamp > currentTimestamp+30 {
		return errors.New("request expired")
	}

	unsignedStr := string(gp.Body) + timestampStr + config.Toml.JWT.GetAgentKey()
	h := sha256.New()
	h.Write([]byte(unsignedStr))
	expected := base64.URLEncoding.EncodeToString(h.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(sign), []byte(expected)) != 1 {
		return errors.New("sign error")
	}
	return nil
}
