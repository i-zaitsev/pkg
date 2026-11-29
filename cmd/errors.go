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

func ArgInvalid(arg string) *ErrArgInvalid {
	return &ErrArgInvalid{
		Arg: arg,
	}
}

func (e *ErrArgInvalid) Error() string {
	return fmt.Sprintf("invalid argument: %s", e.Arg)
}

type ErrArgMissing struct {
	Arg string
}

func ArgMissing(arg string) *ErrArgMissing {
	return &ErrArgMissing{
		Arg: arg,
	}
}

func (e *ErrArgMissing) Error() string {
	return fmt.Sprintf("missing argument: %s", e.Arg)
}

type ErrArgMutuallyExclusive struct {
	Args []string
}

func ArgMutuallyExclusive(args ...string) *ErrArgMutuallyExclusive {
	return &ErrArgMutuallyExclusive{
		Args: args,
	}
}

func (e *ErrArgMutuallyExclusive) Error() string {
	return fmt.Sprintf("mutually exclusive arguments: %s", strings.Join(e.Args, ", "))
}

func ScopedError(c Info, err error) error {
	return fmt.Errorf("%s: %w", c.Name(), err)
}
