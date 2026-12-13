// Copyright 2026 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package repo

import "testing"

func TestExtractTag(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "empty", raw: "", want: ""},
		{name: "branches only", raw: " (HEAD -> goploy, origin/dev)", want: ""},
		{name: "single tag", raw: " (tag: v1.0.0)", want: "v1.0.0"},
		{name: "tag after head", raw: " (HEAD -> goploy, tag: v1.0.0, origin/main)", want: "v1.0.0"},
		{name: "scoped tag after head", raw: " (HEAD -> goploy, tag: @scope/pkg@1.0.0, origin/release-scoped)", want: "@scope/pkg@1.0.0"},
		{name: "multiple tags picks first", raw: " (HEAD -> goploy, tag: v2.0.0, tag: v1.0.0)", want: "v2.0.0"},
		{name: "branch name containing tag prefix", raw: " (HEAD -> goploy, origin/feat/tag: demo)", want: ""},
		{name: "malformed without parens", raw: "tag: v1.0.0", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractTag(tt.raw); got != tt.want {
				t.Errorf("extractTag(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}
