// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/i-zaitsev/pkg/assert"
)

// writeFiles creates a temporary directory with files of package p, each a
// map from a slash-separated path to the body after the package clause.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		assert.NotErr(t, os.MkdirAll(filepath.Dir(path), 0o755))
		assert.NotErr(t, os.WriteFile(path, []byte("package p\n\n"+body), 0o644))
	}
	return dir
}

// runUndoc runs the command with args and returns its exit code and output.
func runUndoc(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRun_listsAcrossDirs(t *testing.T) {
	a := writeFiles(t, map[string]string{"x.go": "func X() {}\n"})
	b := writeFiles(t, map[string]string{"sub/y.go": "// Y is documented.\nfunc Y() {}\nfunc y() {}\n"})

	code, stdout, stderr := runUndoc(a, b)

	assert.Eq(t, code, 0)
	assert.Eq(t, stderr, "")
	assert.Eq(t, stdout,
		"1. "+filepath.Join(a, "x.go")+":3 X\n"+
			"2. "+filepath.Join(b, "sub", "y.go")+":5 y\n")
}

func TestRun_defaultsToCurrentDir(t *testing.T) {
	t.Chdir(writeFiles(t, map[string]string{"x.go": "func X() {}\n"}))

	code, stdout, _ := runUndoc()

	assert.Eq(t, code, 0)
	assert.Eq(t, stdout, "1. x.go:3 X\n")
}

func TestRun_flags(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"x.go":      "func X() {}\nfunc x() {}\n",
		"x_test.go": "func helper() {}\n",
	})
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"none", nil, "1. x.go:3 X\n2. x.go:4 x\n"},
		{"exported", []string{"-exported"}, "1. x.go:3 X\n"},
		{"tests", []string{"-tests"}, "1. x.go:3 X\n2. x.go:4 x\n3. x_test.go:3 helper\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(dir)

			code, stdout, _ := runUndoc(tt.args...)

			assert.Eq(t, code, 0)
			assert.Eq(t, stdout, tt.want)
		})
	}
}

func TestRun_nothingToReport(t *testing.T) {
	dir := writeFiles(t, map[string]string{"x.go": "// X is documented.\nfunc X() {}\n"})

	code, stdout, stderr := runUndoc(dir)

	assert.Eq(t, code, 0)
	assert.Eq(t, stdout, "")
	assert.Eq(t, stderr, "")
}

func TestRun_help(t *testing.T) {
	code, stdout, stderr := runUndoc("-h")

	assert.Eq(t, code, 0)
	assert.Eq(t, stderr, "")
	assert.ContainsAll(t, stdout, "Usage: undoc [flags] [dir ...]", "-exported", "-tests")
}

func TestRun_errors(t *testing.T) {
	bad := writeFiles(t, map[string]string{"bad.go": "func {\n"})
	missing := filepath.Join(t.TempDir(), "missing")
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"unknown_flag", []string{"-nope"}, "error: undoc: flag provided but not defined: -nope\n"},
		{"missing_dir", []string{missing}, "error: undoc: invalid argument: " + missing + "\n"},
		{"syntax_error", []string{bad}, "error: undoc: " + bad + ": bad.go:3:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := runUndoc(tt.args...)

			assert.Eq(t, code, 1)
			assert.Eq(t, stdout, "")
			assert.Contains(t, stderr, tt.want)
		})
	}
}
