// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Undoc lists the Go functions and methods that have no doc comment.
//
// Usage:
//
//	undoc [-exported] [-tests] [dir ...]
//
// Undoc walks each dir, "." by default, and prints one numbered line per
// function: its position and its name, with the receiver type for methods.
// It skips test files unless -tests is set, generated files, and the
// vendor, testdata, and hidden directories.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/i-zaitsev/pkg/cmd"
	"github.com/i-zaitsev/pkg/undoc"
)

// env is the environment that the command runs in.
type env struct {
	stdout io.Writer
}

// undocCmd lists the undocumented functions of the dirs.
type undocCmd struct {
	fs   *flag.FlagSet
	opts undoc.Options
	dirs []string
}

// newUndoc returns the command with its flags defined.
func newUndoc() *undocCmd {
	c := &undocCmd{}
	c.fs = cmd.NewFlagSet(c)
	c.fs.BoolVar(&c.opts.Exported, "exported", false, "list exported names only")
	c.fs.BoolVar(&c.opts.Tests, "tests", false, "include _test.go files")
	return c
}

// Name returns the name of the command.
func (c *undocCmd) Name() string { return "undoc" }

// Desc returns a one-line description of the command.
func (c *undocCmd) Desc() string { return "List Go functions and methods that have no doc comment." }

// Args returns the positional arguments of the command.
func (c *undocCmd) Args() string { return "[dir ...]" }

// Parse sets the options from the flags and the dirs from the rest of args.
// Each dir must be an existing directory.
func (c *undocCmd) Parse(args []string) error {
	if err := c.fs.Parse(args); err != nil {
		return cmd.ScopedError(c, err)
	}
	c.dirs = c.fs.Args()
	if len(c.dirs) == 0 {
		c.dirs = []string{"."}
	}
	for _, dir := range c.dirs {
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			return cmd.ScopedError(c, cmd.ArgInvalid(dir))
		}
	}
	return nil
}

// Run writes a numbered line for each function without a doc comment to
// the standard output of e. The numbers run on across the dirs.
func (c *undocCmd) Run(e *env) error {
	n := 0
	for _, dir := range c.dirs {
		funcs, err := undoc.Find(os.DirFS(dir), c.opts)
		if err != nil {
			if dir != "." {
				err = fmt.Errorf("%s: %w", dir, err)
			}
			return cmd.ScopedError(c, err)
		}
		for _, f := range funcs {
			n++
			path := filepath.Join(dir, filepath.FromSlash(f.Path))
			if _, err := fmt.Fprintf(e.stdout, "%d. %s:%d %s\n", n, path, f.Line, f.Name); err != nil {
				return err
			}
		}
	}
	return nil
}

// printUsage writes the usage of c and its flags to w.
func printUsage(w io.Writer, c *undocCmd) {
	_, _ = fmt.Fprintf(w, "Usage: %s [flags] %s\n\n%s\n\nFlags:\n", c.Name(), c.Args(), c.Desc())
	c.fs.SetOutput(w)
	c.fs.PrintDefaults()
}

// main runs undoc and exits with its status code.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes undoc with args and returns the exit status. Help goes to
// stdout and errors to stderr.
func run(args []string, stdout, stderr io.Writer) int {
	c := newUndoc()
	err := c.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		printUsage(stdout, c)
		return 0
	}
	if err == nil {
		err = c.Run(&env{stdout: stdout})
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}
