// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package atom

import (
	"sort"
	"testing"
)

func TestKnown(t *testing.T) {
	for _, s := range testAtomList {
		if atom := Lookup([]byte(s)); atom.String() != s {
			t.Errorf(
				"Lookup(%q) = %#x (%q)", // format
				s,                       // args
				uint32(atom),            // args
				atom.String(),           // args
			)
		}
	}
}

func TestHits(t *testing.T) {
	for _, a := range table {
		if a == 0 {
			continue
		}
		got := Lookup([]byte(a.String()))
		if got != a {
			t.Errorf(
				"Lookup(%q) = %#x, want %#x", // format
				a.String(),                   // args
				uint32(got),                  // args
				uint32(a),                    // args
			)
		}
	}
}

func TestMisses(t *testing.T) {
	testCases := []string{
		"",
		"\x00",
		"\xff",
		"A",
		"DIV",
		"Div",
		"dIV",
		"aa",
		"a\x00",
		"ab",
		"abb",
		"abbr0",
		"abbr ",
		" abbr",
		" a",
		"acceptcharset",
		"acceptCharset",
		"accept_charset",
		"h0",
		"h1h2",
		"h7",
		"onClick",
		"λ",
		// The following string has the same hash (0xa1d7fab7) as "onmouseover".
		"\x00\x00\x00\x00\x00\x50\x18\xae\x38\xd0\xb7",
	}
	for _, tc := range testCases {
		got := Lookup([]byte(tc))
		if got != 0 {
			t.Errorf(
				"Lookup(%q): got %d, want 0", // format
				tc,                           // args
				got,                          // args
			)
		}
	}
}

func TestForeignObject(t *testing.T) {
	const (
		afo = Foreignobject
		afO = ForeignObject
		sfo = "foreignobject"
		sfO = "foreignObject"
	)
	if got := Lookup([]byte(sfo)); got != afo {
		t.Errorf(
			"Lookup(%q): got %#v, want %#v", // format
			sfo,                             // args
			got,                             // args
			afo,                             // args
		)
	}
	if got := Lookup([]byte(sfO)); got != afO {
		t.Errorf(
			"Lookup(%q): got %#v, want %#v", // format
			sfO,                             // args
			got,                             // args
			afO,                             // args
		)
	}
	if got := afo.String(); got != sfo {
		t.Errorf(
			"Atom(%#v).String(): got %q, want %q", // format
			afo,                                   // args
			got,                                   // args
			sfo,                                   // args
		)
	}
	if got := afO.String(); got != sfO {
		t.Errorf(
			"Atom(%#v).String(): got %q, want %q", // format
			afO,                                   // args
			got,                                   // args
			sfO,                                   // args
		)
	}
}

func BenchmarkLookup(b *testing.B) {
	sortedTable := make([]string, 0, len(table))
	for _, a := range table {
		if a != 0 {
			sortedTable = append(sortedTable, a.String())
		}
	}
	sort.Strings(sortedTable)

	x := make([][]byte, 1000)
	for i := range x {
		x[i] = []byte(sortedTable[i%len(sortedTable)])
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, s := range x {
			Lookup(s)
		}
	}
}
