// Excerpt from src/go/types/issues_test.go, Go 1.26.3, https://go.googlesource.com/go. Copyright 2013 The Go Authors. BSD-3-Clause.
// Kept because the helper it calls is declared in another file and panics on a type error, so this test does check something.
package types

import "testing"

func TestIssue34151(t *testing.T) {
	const asrc = `package a; type I interface{ M() }; type T struct { F interface { I } }`
	const bsrc = `package b; import "a"; type T struct { F interface { a.I } }; var _ = a.T(T{})`

	a := mustTypecheck(asrc, nil, nil)

	conf := Config{Importer: importHelper{pkg: a}}
	mustTypecheck(bsrc, &conf, nil)
}
