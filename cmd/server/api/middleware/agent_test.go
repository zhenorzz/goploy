// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package middleware

import (
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/zhenorzz/goploy/config"
	"github.com/zhenorzz/goploy/internal/server"
)

func signAgentRequest(body []byte, timestamp int64, key string) string {
	h := sha256.New()
	h.Write([]byte(string(body) + strconv.FormatInt(timestamp, 10) + key))
	return base64.URLEncoding.EncodeToString(h.Sum(nil))
}

func TestCheckSignUsesIsolatedAgentKeyAndTimeWindow(t *testing.T) {
	origJWT := config.Toml.JWT
	defer func() { config.Toml.JWT = origJWT }()

	config.Toml.JWT = config.JWTConfig{
		Key: "web-jwt-secret",
	}

	now := time.Now().Unix()
	body := []byte(`{"serverId":1}`)

	// Valid signature with AgentKey must pass.
	validGP := &server.Goploy{
		Body: body,
		URLQuery: url.Values{
			"timestamp": {strconv.FormatInt(now, 10)},
			"sign":      {signAgentRequest(body, now, config.Toml.JWT.GetAgentKey())},
		},
	}
	if err := CheckSign(validGP); err != nil {
		t.Fatalf("expected valid agent signature to pass, got: %v", err)
	}

	// Signature computed with JWT.Key instead of AgentKey must fail.
	jwtSignedGP := &server.Goploy{
		Body: body,
		URLQuery: url.Values{
			"timestamp": {strconv.FormatInt(now, 10)},
			"sign":      {signAgentRequest(body, now, config.Toml.JWT.Key)},
		},
	}
	if err := CheckSign(jwtSignedGP); err == nil {
		t.Fatal("expected signature using JWT.Key to fail")
	}

	// Far-future timestamp must be rejected.
	future := now + 60
	futureGP := &server.Goploy{
		Body: body,
		URLQuery: url.Values{
			"timestamp": {strconv.FormatInt(future, 10)},
			"sign":      {signAgentRequest(body, future, config.Toml.JWT.GetAgentKey())},
		},
	}
	if err := CheckSign(futureGP); err == nil {
		t.Fatal("expected future timestamp to be rejected")
	}

	// Expired past timestamp must be rejected.
	past := now - 60
	pastGP := &server.Goploy{
		Body: body,
		URLQuery: url.Values{
			"timestamp": {strconv.FormatInt(past, 10)},
			"sign":      {signAgentRequest(body, past, config.Toml.JWT.GetAgentKey())},
		},
	}
	if err := CheckSign(pastGP); err == nil {
		t.Fatal("expected expired timestamp to be rejected")
	}
}
