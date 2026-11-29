// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package cmd

import (
	"fmt"
	"strings"
)

type ErrArgInvalid struct {
	Arg string
}

// ArgInvalid returns an error for the argument arg that has an invalid value.
func ArgInvalid(arg string) *ErrArgInvalid {
	return &ErrArgInvalid{
		Arg: arg,
	}
}

// Error returns a message like "invalid argument: -mode".
func (e *ErrArgInvalid) Error() string {
	return fmt.Sprintf("invalid argument: %s", e.Arg)
}

type ErrArgMissing struct {
	Arg string
}

// ArgMissing returns an error for the required argument arg that is not given.
func ArgMissing(arg string) *ErrArgMissing {
	return &ErrArgMissing{
		Arg: arg,
	}
}

// Error returns a message like "missing argument: name".
func (e *ErrArgMissing) Error() string {
	return fmt.Sprintf("missing argument: %s", e.Arg)
}

type ErrArgMutuallyExclusive struct {
	Args []string
}

// ArgMutuallyExclusive returns an error for the args that cannot be used
// together.
func ArgMutuallyExclusive(args ...string) *ErrArgMutuallyExclusive {
	return &ErrArgMutuallyExclusive{
		Args: args,
	}
}

// Error returns a message like "mutually exclusive arguments: -a, -b".
func (e *ErrArgMutuallyExclusive) Error() string {
	return fmt.Sprintf("mutually exclusive arguments: %s", strings.Join(e.Args, ", "))
}

// ScopedError prefixes err with the name of the command c, so that
// "missing argument: name" becomes "greet: missing argument: name".
// The result wraps err, so errors.Is and errors.As still match it.
func ScopedError(c Info, err error) error {
	return fmt.Errorf("%s: %w", c.Name(), err)
}
