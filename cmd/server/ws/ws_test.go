// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package ws

import (
	"net/http"
	"testing"

	"github.com/zhenorzz/goploy/config"
)

func TestCheckOrigin(t *testing.T) {
	origCORS := config.Toml.CORS
	defer func() { config.Toml.CORS = origCORS }()

	config.Toml.CORS = config.CORSConfig{
		Enabled:     true,
		Origins:     "https://ui.example.com, http://localhost:8000",
		Credentials: true,
	}

	tests := []struct {
		name   string
		host   string
		origin string
		want   bool
	}{
		{"same host", "goploy.example.com", "https://goploy.example.com", true},
		{"same host with port", "127.0.0.1:3001", "http://127.0.0.1:3001", true},
		{"substring host spoofing rejected", "goploy.example.com", "https://goploy.example.com.evil.com", false},
		{"different port rejected", "127.0.0.1:3001", "http://127.0.0.1:9999", false},
		{"empty origin rejected", "goploy.example.com", "", false},
		{"exact cors whitelist allowed", "goploy.example.com", "https://ui.example.com", true},
		{"partial cors prefix rejected", "goploy.example.com", "https://ui.example", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := &http.Request{Host: tc.host, Header: http.Header{}}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if got := checkOrigin(req); got != tc.want {
				t.Fatalf("checkOrigin(host=%q, origin=%q) = %v, want %v", tc.host, tc.origin, got, tc.want)
			}
		})
	}
}
