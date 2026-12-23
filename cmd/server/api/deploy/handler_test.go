// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package deploy

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/zhenorzz/goploy/config"
	"github.com/zhenorzz/goploy/internal/server"
	"github.com/zhenorzz/goploy/internal/server/response"
)

func TestCallbackHandlerRejectsInvalidSignatures(t *testing.T) {
	origKey := config.Toml.JWT.Key
	defer func() { config.Toml.JWT.Key = origKey }()
	config.Toml.JWT.Key = "test-signing-key-32-bytes-minimum"

	futureExp := time.Now().Add(time.Hour).Unix()
	futureExpStr := strconv.FormatInt(futureExp, 10)
	validSignForID1 := signReviewCallback(1, futureExp)

	pastExp := time.Now().Add(-time.Hour).Unix()
	pastExpStr := strconv.FormatInt(pastExp, 10)
	pastSign := signReviewCallback(1, pastExp)

	tests := []struct {
		name  string
		query url.Values
	}{
		{
			name:  "missing sign and expires",
			query: url.Values{"project_review_id": {"1"}},
		},
		{
			name:  "missing sign",
			query: url.Values{"project_review_id": {"1"}, "expires": {futureExpStr}},
		},
		{
			name:  "forged sign",
			query: url.Values{"project_review_id": {"1"}, "expires": {futureExpStr}, "sign": {strings.Repeat("a", 64)}},
		},
		{
			name:  "tampered review id",
			query: url.Values{"project_review_id": {"2"}, "expires": {futureExpStr}, "sign": {validSignForID1}},
		},
		{
			name:  "tampered expires",
			query: url.Values{"project_review_id": {"1"}, "expires": {strconv.FormatInt(futureExp+1, 10)}, "sign": {validSignForID1}},
		},
		{
			name:  "expired valid sign",
			query: url.Values{"project_review_id": {"1"}, "expires": {pastExpStr}, "sign": {pastSign}},
		},
	}

	d := Deploy{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gp := &server.Goploy{URLQuery: tc.query}
			resp := d.Callback(gp)
			jsonResp, ok := resp.(response.JSON)
			if !ok {
				t.Fatalf("expected response.JSON, got %T", resp)
			}
			if jsonResp.Code != response.Deny {
				t.Fatalf("expected response.Deny (%d), got %d (%s)", response.Deny, jsonResp.Code, jsonResp.Message)
			}
		})
	}
}
