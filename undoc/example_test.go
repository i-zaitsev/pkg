// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package undoc_test

import (
	"fmt"
	"testing/fstest"

	"github.com/i-zaitsev/pkg/undoc"
)

func Example() {
	fsys := fstest.MapFS{
		"queue/queue.go": {Data: []byte(`package queue

// Queue is a FIFO queue.
type Queue[T any] struct{ items []T }

// Push adds v to the back of the queue.
func (q *Queue[T]) Push(v T) { q.items = append(q.items, v) }

func (q *Queue[T]) Len() int { return len(q.items) }

func grow(n int) int { return 2 * n }
`)},
	}

	funcs, err := undoc.Find(fsys, undoc.Options{Exported: true})
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, f := range funcs {
		fmt.Printf("%s:%d %s\n", f.Path, f.Line, f.Name)
	}
	// Output:
	// queue/queue.go:9 *Queue.Len
}
