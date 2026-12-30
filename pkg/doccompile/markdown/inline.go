package markdown

import "strings"

func parseInline(s string) []inlineNode {
	return parseInlineContext(s, false)
}

func parseInlineContext(s string, inLink bool) []inlineNode {
	var nodes []inlineNode
	var text strings.Builder

	flush := func() {
		if text.Len() > 0 {
			nodes = append(nodes, textNode{text: text.String()})
			text.Reset()
		}
	}

	i := 0
	for i < len(s) {
		c := s[i]
		switch c {
		case '\\':
			if i+1 < len(s) && isEscapable(s[i+1]) {
				text.WriteByte(s[i+1])
				i += 2
				continue
			}
			text.WriteByte(c)
			i++
		case '`':
			n := 1
			for i+n < len(s) && s[i+n] == '`' {
				n++
			}
			if j := findClosingBackticks(s, i+n, n); j >= 0 {
				flush()
				content := strings.ReplaceAll(s[i+n:j], "\n", " ")
				if len(content) >= 2 && content[0] == ' ' && content[len(content)-1] == ' ' && strings.TrimSpace(content) != "" {
					content = content[1 : len(content)-1]
				}
				nodes = append(nodes, codeSpanNode{text: content})
				i = j + n
				continue
			}
			text.WriteByte(c)
			i++
		case '!':
			if i+1 < len(s) && s[i+1] == '[' {
				if node, next, ok := parseInlineLinkOrImage(s, i, true); ok {
					flush()
					nodes = append(nodes, node)
					i = next
					continue
				}
			}
			text.WriteByte(c)
			i++
		case '[':
			if i+1 < len(s) && s[i+1] == '^' {
				unsupported("footnotes")
			}
			if node, next, ok := parseInlineLinkOrImage(s, i, false); ok {
				flush()
				nodes = append(nodes, node)
				i = next
				continue
			}
			if j := findClosingBracket(s, i); j >= 0 && j+1 < len(s) && s[j+1] == '[' {
				unsupported("reference links")
			}
			text.WriteByte(c)
			i++
		case '<':
			if isInlineAutolink(s[i:]) {
				unsupported("autolinks")
			}
			if isInlineHTMLTag(s[i:]) {
				unsupported("raw HTML")
			}
			text.WriteByte(c)
			i++
		case '~':
			if i+1 < len(s) && s[i+1] == '~' {
				unsupported("strikethrough")
			}
			text.WriteByte(c)
			i++
		case '$':
			if isMathAt(s, i) {
				unsupported("math")
			}
			text.WriteByte(c)
			i++
		case '*':
			if node, next, ok := parseStarEmphasis(s, i); ok {
				flush()
				nodes = append(nodes, node)
				i = next
				continue
			}
			text.WriteByte(c)
			i++
		case '_':
			checkUnderscoreEmphasis(s, i)
			text.WriteByte(c)
			i++
		default:
			if !inLink && (c == 'h' || c == 'f' || c == 'w') && isBareAutolinkAt(s, i) {
				unsupported("autolinks")
			}
			text.WriteByte(c)
			i++
		}
	}
	flush()
	return nodes
}

func parseStarEmphasis(s string, i int) (inlineNode, int, bool) {
	run := 1
	for i+run < len(s) && s[i+run] == '*' {
		run++
	}
	if run >= 2 {
		contentStart := i + 2
		if j := findDelimiter(s, contentStart, "**"); j > contentStart {
			content := s[contentStart:j]
			if content[0] != ' ' && content[0] != '\t' && content[len(content)-1] != ' ' && content[len(content)-1] != '\t' {
				return strongNode{children: parseInline(content)}, j + 2, true
			}
		}
	}
	contentStart := i + 1
	if j := findDelimiter(s, contentStart, "*"); j > contentStart {
		content := s[contentStart:j]
		if content[0] != ' ' && content[0] != '\t' && content[len(content)-1] != ' ' && content[len(content)-1] != '\t' {
			return emphNode{children: parseInline(content)}, j + 1, true
		}
	}
	return nil, i, false
}

func findDelimiter(s string, start int, delim string) int {
	for i := start; i+len(delim) <= len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			continue
		}
		if s[i] == '`' {
			n := 1
			for i+n < len(s) && s[i+n] == '`' {
				n++
			}
			if j := findClosingBackticks(s, i+n, n); j >= 0 {
				i = j + n - 1
				continue
			}
		}
		if strings.HasPrefix(s[i:], delim) {
			if delim == "*" && i+1 < len(s) && s[i+1] == '*' {
				i++
				continue
			}
			if delim == "*" && i > start && s[i-1] == '*' {
				continue
			}
			return i
		}
	}
	return -1
}

func checkUnderscoreEmphasis(s string, i int) {
	if i > 0 && isWordChar(s[i-1]) {
		return
	}
	run := 1
	for i+run < len(s) && s[i+run] == '_' {
		run++
	}
	if i+run >= len(s) || s[i+run] == ' ' || s[i+run] == '\t' || s[i+run] == '\n' {
		return
	}
	delim := strings.Repeat("_", run)
	start := i + run
	for j := start; j+len(delim) <= len(s); j++ {
		if s[j] == '\\' && j+1 < len(s) {
			j++
			continue
		}
		if !strings.HasPrefix(s[j:], delim) {
			continue
		}
		after := j + run
		if after < len(s) && isWordChar(s[after]) {
			continue
		}
		if j > start {
			unsupported("underscore emphasis")
		}
	}
}

func parseInlineLinkOrImage(s string, i int, isImage bool) (inlineNode, int, bool) {
	open := i
	if isImage {
		open = i + 1
		if open >= len(s) || s[open] != '[' {
			return nil, i, false
		}
	}
	closeBracket := findClosingBracket(s, open)
	if closeBracket < 0 {
		return nil, i, false
	}
	label := s[open+1 : closeBracket]
	next := closeBracket + 1
	if next >= len(s) || s[next] != '(' {
		if next < len(s) && s[next] == '[' {
			unsupported("reference links")
		}
		return nil, i, false
	}
	dest, end, ok := parseLinkDestination(s, next+1)
	if !ok {
		return nil, i, false
	}
	if isImage {
		return imageNode{
			src: dest,
			alt: plainText(parseInline(label)),
		}, end, true
	}
	return linkNode{
		dest:     dest,
		children: parseInlineContext(label, true),
	}, end, true
}

func parseLinkDestination(s string, pos int) (string, int, bool) {
	for pos < len(s) && (s[pos] == ' ' || s[pos] == '\t' || s[pos] == '\n') {
		pos++
	}
	if pos >= len(s) {
		return "", pos, false
	}
	if s[pos] == '<' {
		unsupported("angle-bracket link destinations")
	}
	start := pos
	depth := 0
	for pos < len(s) {
		c := s[pos]
		if c == '\\' && pos+1 < len(s) {
			pos += 2
			continue
		}
		if c == '(' {
			depth++
			pos++
			continue
		}
		if c == ')' {
			if depth == 0 {
				return s[start:pos], pos + 1, true
			}
			depth--
			pos++
			continue
		}
		if c == ' ' || c == '\t' || c == '\n' {
			j := pos
			for j < len(s) && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n') {
				j++
			}
			if j < len(s) && s[j] == ')' {
				return s[start:pos], j + 1, true
			}
			unsupported("link titles")
		}
		pos++
	}
	return "", pos, false
}

func findClosingBracket(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '\\':
			if i+1 < len(s) {
				i++
			}
		case '`':
			n := 1
			for i+n < len(s) && s[i+n] == '`' {
				n++
			}
			if j := findClosingBackticks(s, i+n, n); j >= 0 {
				i = j + n - 1
			}
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func findClosingBackticks(s string, start int, n int) int {
	for i := start; i+n <= len(s); i++ {
		if s[i] != '`' {
			continue
		}
		run := 1
		for i+run < len(s) && s[i+run] == '`' {
			run++
		}
		if run == n {
			return i
		}
		i += run - 1
	}
	return -1
}

func isEscapable(c byte) bool {
	switch c {
	case '!', '"', '#', '$', '%', '&', '\'', '(', ')', '*', '+', ',', '-', '.', '/',
		':', ';', '<', '=', '>', '?', '@', '[', '\\', ']', '^', '_', '`', '{', '|', '}', '~':
		return true
	}
	return false
}

func isInlineAutolink(s string) bool {
	lower := strings.ToLower(s)
	return strings.HasPrefix(lower, "<http://") ||
		strings.HasPrefix(lower, "<https://") ||
		strings.HasPrefix(lower, "<ftp://") ||
		strings.HasPrefix(lower, "<mailto:")
}

func isInlineHTMLTag(s string) bool {
	if len(s) < 2 {
		return false
	}
	if strings.HasPrefix(s, "<!--") || strings.HasPrefix(s, "<!") || strings.HasPrefix(s, "<?") {
		return true
	}
	if s[1] == '/' {
		return len(s) > 2 && isASCIILetter(s[2])
	}
	return isASCIILetter(s[1])
}

func isBareAutolinkAt(s string, i int) bool {
	if i > 0 && isWordChar(s[i-1]) {
		return false
	}
	rest := strings.ToLower(s[i:])
	return strings.HasPrefix(rest, "http://") ||
		strings.HasPrefix(rest, "https://") ||
		strings.HasPrefix(rest, "ftp://") ||
		strings.HasPrefix(rest, "www.")
}

func isMathAt(s string, i int) bool {
	if i+1 < len(s) && s[i+1] == '$' {
		return true
	}
	if i+1 >= len(s) || s[i+1] == ' ' || s[i+1] == '\t' || s[i+1] == '\n' {
		return false
	}
	for j := i + 1; j < len(s) && s[j] != '\n'; j++ {
		if s[j] == '\\' && j+1 < len(s) {
			j++
			continue
		}
		if s[j] == '$' {
			if s[j-1] != ' ' && s[j-1] != '\t' {
				return true
			}
			return false
		}
	}
	return false
}

func plainText(nodes []inlineNode) string {
	var b strings.Builder
	for _, n := range nodes {
		switch node := n.(type) {
		case textNode:
			b.WriteString(node.text)
		case codeSpanNode:
			b.WriteString(node.text)
		case linkNode:
			b.WriteString(plainText(node.children))
		case imageNode:
			b.WriteString(node.alt)
		case strongNode:
			b.WriteString(plainText(node.children))
		case emphNode:
			b.WriteString(plainText(node.children))
		}
	}
	return b.String()
}

func isASCIILetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isWordChar(c byte) bool {
	return isASCIILetter(c) || c >= '0' && c <= '9'
}
