package dictmgr

import "testing"

func TestWordLinkTerm(t *testing.T) {
	tests := []struct {
		url  string
		term string
		ok   bool
	}{
		{"bword://target", "target", true},
		{"entry://target", "target", true},
		{"ENTRY://target", "target", true},
		{"entry://ABO%20system", "ABO system", true},
		{"entry://ABO+system", "ABO+system", true},
		{"entry://word#section", "word", true},
		{"entry://%E6%97%A5%E6%9C%AC%E8%AA%9E", "日本語", true},
		{"entry://100%", "100%", true},
		{"entry://", "", false},
		{"http://example.com", "", false},
		{"query://target", "", false},
		{"target", "", false},
	}
	for _, test := range tests {
		term, ok := WordLinkTerm(test.url)
		if term != test.term || ok != test.ok {
			t.Errorf(
				"WordLinkTerm(%q) = (%q, %v), want (%q, %v)", // format
				test.url,  // args
				term,      // args
				ok,        // args
				test.term, // args
				test.ok,   // args
			)
		}
	}
}

func TestHrefWordLinkSub(t *testing.T) {
	p := &DictProcessor{}
	tests := []struct {
		in  string
		out string
	}{
		{
			`<a href="entry://ABO%20system">x</a>`,
			`<a href="ABO system">x</a>`,
		},
		{
			`<a href='entry://ABO%20system'>x</a>`,
			`<a href='ABO system'>x</a>`,
		},
		{
			`<a href="ENTRY://%E6%97%A5%E6%9C%AC%E8%AA%9E">x</a>`,
			`<a href="日本語">x</a>`,
		},
		{
			`<a href="entry://Harry">x</a>`,
			`<a href="Harry">x</a>`,
		},
		{
			`<a href="entry://word#section">x</a>`,
			`<a href="word">x</a>`,
		},
		{
			`<a href="bword://fl&#x205;k">x</a>`,
			`<a href="flȅk">x</a>`,
		},
		{
			`<a href="bword://a&amp;b">x</a>`,
			`<a href="a&amp;b">x</a>`,
		},
		{
			`<a href="http://example.com">x</a>`,
			`<a href="http://example.com">x</a>`,
		},
		{
			`<a href="entry://">x</a>`,
			`<a href="entry://">x</a>`,
		},
	}
	for _, test := range tests {
		got := hrefWordLinkRE.ReplaceAllStringFunc(test.in, p.hrefWordLinkSub)
		if got != test.out {
			t.Errorf(
				"in=%q got=%q want=%q", // format
				test.in,                // args
				got,                    // args
				test.out,               // args
			)
		}
	}
}
