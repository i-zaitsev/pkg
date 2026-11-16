// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package dotenv

import (
	"io"
	"os"
	"path"
	"testing"

	"github.com/i-zaitsev/pkg/assert"
)

func TestNew_NoFile(t *testing.T) {
	vars, err := New()
	assert.NotErr(t, err)
	assert.LenMap(t, vars, 0)
}

func TestNew_WithEmptyFile(t *testing.T) {
	_ = createEnvFile(t)
	vars, err := New()
	assert.NotErr(t, err)
	assert.LenMap(t, vars, 0)
}

func TestNew_WithFile(t *testing.T) {
	oldFile := DefaultFileName

	defer func() {
		DefaultFileName = oldFile
	}()

	DefaultFileName = createEnvFile(t,
		"#comment: ignored",
		"first_key = 1",
		"#   comment not first line with spaces ignored   #",
		"second_key   =    'second'",
	)
	vars, err := New()
	assert.NotErr(t, err)
	assert.LenMap(t, vars, 2)
	assert.Val(t, vars["first_key"]).NotZero().Eq("1")
	assert.Val(t, vars["second_key"]).NotZero().Eq("'second'")
}

func TestNew_EnvVarsFallback(t *testing.T) {
	oldFile := DefaultFileName
	_ = os.Setenv("KEY_FROM_ENV", "1")
	_ = os.Setenv("KEY_FROM_ENV_REPLACED", "3")

	defer func() {
		DefaultFileName = oldFile
		_ = os.Unsetenv("KEY_FROM_ENV")
		_ = os.Unsetenv("KEY_FROM_ENV_REPLACED")
	}()

	DefaultFileName = createEnvFile(t,
		"KEY_FROM_ENV =",
		"key_in_file = 2",
		"KEY_FROM_ENV_REPLACED = never",
	)
	vars, err := New()
	assert.NotErr(t, err)
	assert.LenMap(t, vars, 3)
	assert.Val(t, vars["KEY_FROM_ENV"]).NotZero().Eq("1")
	assert.Val(t, vars["key_in_file"]).NotZero().Eq("2")
	assert.Val(t, vars["KEY_FROM_ENV_REPLACED"]).NotZero().Eq("3")
}

func TestPopulate_SkipsInvalidLines(t *testing.T) {
	fileName := createEnvFile(t,
		"no_equals_sign",
		"empty_value =",
		"valid = ok",
	)
	vars := make(EnvVars)
	err := Populate(vars, fileName)
	assert.NotErr(t, err)
	assert.LenMap(t, vars, 2)
	assert.Eq(t, vars["valid"], "ok")
	assert.Eq(t, vars["empty_value"], "")
}

func TestPopulate_ValueWithEquals(t *testing.T) {
	fileName := createEnvFile(t,
		"dsn = postgres://user:pass@db/app?sslmode=disable",
	)
	vars := make(EnvVars)
	err := Populate(vars, fileName)
	assert.NotErr(t, err)
	assert.Eq(t, vars["dsn"], "postgres://user:pass@db/app?sslmode=disable")
}

func TestPopulate_LastDuplicateWins(t *testing.T) {
	fileName := createEnvFile(t,
		"key = first",
		"key = second",
	)
	vars := EnvVars{"other": "kept"}
	err := Populate(vars, fileName)
	assert.NotErr(t, err)
	assert.LenMap(t, vars, 2)
	assert.Eq(t, vars["key"], "second")
	assert.Eq(t, vars["other"], "kept")
}

func TestPopulate_ReadError(t *testing.T) {
	vars := make(EnvVars)
	err := Populate(vars, t.TempDir())
	assert.Err(t, err)
}

func createEnvFile(t *testing.T, lines ...string) string {
	t.Helper()
	tmpDir := t.TempDir()
	tmpFile := path.Join(tmpDir, ".env")
	fp, err := os.Create(tmpFile)
	if err != nil {
		t.Fatal("cannot create tmp file")
	}
	defer func() { _ = fp.Close() }()
	for _, line := range lines {
		_, _ = io.WriteString(fp, line+"\n")
	}
	return tmpFile
}
