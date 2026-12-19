package headerlib

import (
	"strings"
	"testing"
)

func Test_joinWithMaxLen(t *testing.T) {
	test := func(maxLen int, sep string, out string, strs ...string) {
		actual, usedCount := joinWithMaxLen(strs, sep, maxLen)
		if actual != out {
			t.Fatalf(
				"expected %#v, actual %#v", // format
				out,                        // args
				actual,                     // args
			)
		}
		if strings.Join(strs[:usedCount], sep) != out {
			t.Fatalf("bad usedStrs with %d items", usedCount)
		}
	}
	test(
		0,   // maxLen
		"|", // sep
		"a", // out
		"a", // strs
	)
	test(
		20,  // maxLen
		"|", // sep
		"a", // out
		"a", // strs
	)
	test(
		20,    // maxLen
		" | ", // sep
		"a",   // out
		"a",   // strs
	)
	test(
		20,      // maxLen
		" | ",   // sep
		"a | b", // out
		"a",     // strs
		"b",     // strs
	)
	test(
		1,     // maxLen
		" | ", // sep
		"a",   // out
		"a",   // strs
		"b",   // strs
	)
	test(
		2,     // maxLen
		" | ", // sep
		"a",   // out
		"a",   // strs
		"b",   // strs
	)
	test(
		3,     // maxLen
		" | ", // sep
		"a",   // out
		"a",   // strs
		"b",   // strs
	)
	test(
		4,     // maxLen
		" | ", // sep
		"a",   // out
		"a",   // strs
		"b",   // strs
	)
	test(
		5,       // maxLen
		" | ",   // sep
		"a | b", // out
		"a",     // strs
		"b",     // strs
	)
	test(
		5,       // maxLen
		" | ",   // sep
		"a | b", // out
		"a",     // strs
		"b",     // strs
		"c",     // strs
	)
	test(
		5,       // maxLen
		" | ",   // sep
		"a | b", // out
		"a",     // strs
		"b",     // strs
		"c",     // strs
		"d",     // strs
	)
	test(
		6,       // maxLen
		" | ",   // sep
		"a | b", // out
		"a",     // strs
		"b",     // strs
		"c",     // strs
	)
	test(
		7,       // maxLen
		" | ",   // sep
		"a | b", // out
		"a",     // strs
		"b",     // strs
		"c",     // strs
	)
	test(
		8,       // maxLen
		" | ",   // sep
		"a | b", // out
		"a",     // strs
		"b",     // strs
		"c",     // strs
	)
	test(
		9,           // maxLen
		" | ",       // sep
		"a | b | c", // out
		"a",         // strs
		"b",         // strs
		"c",         // strs
	)
}
