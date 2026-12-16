// Copyright 2026 The OPA Authors. All rights reserved.
// Use of this source code is governed by an Apache2
// license that can be found in the LICENSE file.

package copypropagation

import (
	"strings"
	"testing"

	"github.com/open-policy-agent/opa/v1/ast"
)

func TestWithOverridePreservesOuterBindings(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		forbidden string
		required  string
	}{
		{
			name:      "input override",
			body:      `role = input.role; data.example.f(role) with input as {"foo": "bar"}`,
			forbidden: "data.example.f(input.role)",
			required:  "role = input.role",
		},
		{
			name:      "data override",
			body:      `role = data.user.role; data.example.f(role) with data.user as {"role": "other"}`,
			forbidden: "data.example.f(data.user.role)",
			required:  "role = data.user.role",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			query := ast.MustParseBody(tc.body)
			got := New(ast.NewVarSet()).WithCompiler(ast.NewCompiler()).Apply(query).String()
			if strings.Contains(got, tc.forbidden) {
				t.Fatalf("outer binding was captured by with override: %s", got)
			}
			if !strings.Contains(got, tc.required) {
				t.Fatalf("binding needed outside the override was lost: %s", got)
			}
		})
	}
}
