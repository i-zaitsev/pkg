// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Package dotenv reads KEY=VALUE pairs from a .env file.
package dotenv

import (
	"bufio"
	"errors"
	"os"
	"strings"
)

// DefaultFileName is the file read by New and NewWithEnviron.
var DefaultFileName = ".env"

// EnvVars maps variable names to their values.
type EnvVars map[string]string

// New reads DefaultFileName and lets non-empty process environment variables
// override the values of the keys found in the file.
func New() (EnvVars, error) {
	return NewWithEnviron(true)
}

// NewWithEnviron reads DefaultFileName. If useEnviron is true, non-empty
// process environment variables override the values of the keys found in
// the file. A missing file yields an empty EnvVars.
func NewWithEnviron(useEnviron bool) (EnvVars, error) {
	vars := make(EnvVars)
	if err := Populate(vars, DefaultFileName); err != nil {
		return nil, err
	}
	if useEnviron {
		for k := range vars {
			fallback := os.Getenv(k)
			if fallback != "" {
				vars[k] = fallback
			}
		}
	}
	return vars, nil
}

// Populate adds the pairs found in fileName to vars, overwriting existing keys.
// Blank lines, lines starting with "#", and lines without "=" are skipped.
// A missing file is not an error.
func Populate(vars EnvVars, fileName string) error {
	f, err := os.Open(fileName)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	defer func() { _ = f.Close() }()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		vars[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return s.Err()
}
