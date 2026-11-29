// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Package undoc finds Go functions and methods that have no doc comment.
//
// A comment that holds only directives, such as //go:noinline, does not
// count as a doc comment. Generated files and the vendor, testdata, and
// hidden directories are skipped.
package undoc

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"strings"
)

// Func is a function or method without a doc comment.
type Func struct {
	Path string // slash-separated, relative to the root of the walked fs.FS
	Line int
	Name string // "Get", or "*T.Get" for a method, without type parameters
}

// Options selects what Find reports.
type Options struct {
	Exported bool // only exported names, and methods of exported types
	Tests    bool // include _test.go files
}

// Find walks fsys and returns the functions without a doc comment,
// ordered by path and then by position in the file.
// A file that does not parse is an error.
func Find(fsys fs.FS, opts Options) ([]Func, error) {
	var found []Func
	fset := token.NewFileSet()
	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name != "." && skipDir(d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		if path.Ext(name) != ".go" || (!opts.Tests && strings.HasSuffix(name, "_test.go")) {
			return nil
		}
		src, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(fset, name, src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		if ast.IsGenerated(f) {
			return nil
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || hasDoc(fn) {
				continue
			}
			fnName := funcName(fn)
			if opts.Exported && !exported(fnName) {
				continue
			}
			found = append(found, Func{Path: name, Line: fset.Position(fn.Pos()).Line, Name: fnName})
		}
		return nil
	})
	return found, err
}

// skipDir reports whether the walk should not descend into the directory name.
func skipDir(name string) bool {
	return name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

// hasDoc reports whether fn has a doc comment with text other than directives.
func hasDoc(fn *ast.FuncDecl) bool {
	return fn.Doc != nil && strings.TrimSpace(fn.Doc.Text()) != ""
}

// funcName returns the name of fn, prefixed with the receiver type for a method.
func funcName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	return receiverType(fn.Recv.List[0].Type) + "." + fn.Name.Name
}

// receiverType returns the receiver type expr as written, without type parameters.
func receiverType(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return "*" + receiverType(t.X)
	case *ast.IndexExpr:
		return receiverType(t.X)
	case *ast.IndexListExpr:
		return receiverType(t.X)
	case *ast.Ident:
		return t.Name
	}
	return "?"
}

// exported reports whether every part of a name from funcName is exported,
// so that "T.Get" is and "*t.Get" is not.
func exported(name string) bool {
	for part := range strings.SplitSeq(strings.TrimPrefix(name, "*"), ".") {
		if !token.IsExported(part) {
			return false
		}
	}
	return true
}
