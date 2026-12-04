package dictmgr

import (
	"net/url"
	"strings"
)

// DecodeWordLinkTerm percent-decodes a word link target as UTF-8.
// Malformed percent sequences are left untouched.
func DecodeWordLinkTerm(term string) string {
	if decoded, err := url.PathUnescape(term); err == nil {
		return decoded
	}
	return term
}

// WordLinkTerm extracts the queried term from a bword:// or entry:// word
// link. The scheme is case-insensitive, and any #fragment is ignored.
// The term is percent-decoded as UTF-8; malformed percent sequences are
// left untouched.
func WordLinkTerm(rawURL string) (string, bool) {
	schemeEnd := strings.Index(rawURL, "://")
	if schemeEnd < 0 {
		return "", false
	}
	switch strings.ToLower(rawURL[:schemeEnd]) {
	case "bword", "entry":
	default:
		return "", false
	}
	term := rawURL[schemeEnd+len("://"):]
	if i := strings.IndexByte(term, '#'); i >= 0 {
		term = term[:i]
	}
	if term == "" {
		return "", false
	}
	return DecodeWordLinkTerm(term), true
}
