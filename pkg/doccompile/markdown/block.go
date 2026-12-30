package markdown

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	footnoteDefRe     = regexp.MustCompile(`^\[\^[^\]]+\]:`)
	referenceDefRe    = regexp.MustCompile(`^\[[^\]]+\]:`)
	explicitHeadingID = regexp.MustCompile(`\{#[^}]+\}\s*$`)
	tableDelimiterRe  = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)+\|?\s*$`)
	htmlTagRe         = regexp.MustCompile(`^<!--|^<![A-Za-z]|^<\?|^</?[A-Za-z][A-Za-z0-9-]*(\s|/?>)`)
)

type markdownParser struct {
	headingIDs map[string]int
}

type listMarker struct {
	indent       int
	ordered      bool
	start        int
	contentStart int
	content      string
}

func (p *markdownParser) parseBlocks(lines []string) []blockNode {
	var nodes []blockNode
	i := 0
	for i < len(lines) {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			i++
			continue
		}

		lead := leadingSpaces(line)
		if lead >= 4 {
			unsupported("indented code blocks")
		}
		if isBlockquoteLine(line) {
			unsupported("blockquotes")
		}
		if strings.HasPrefix(trimmed, "~~~") {
			unsupported("tilde fenced code blocks")
		}
		if footnoteDefRe.MatchString(trimmed) {
			unsupported("footnotes")
		}
		if referenceDefRe.MatchString(trimmed) {
			unsupported("reference links")
		}
		if strings.HasPrefix(trimmed, "$$") {
			unsupported("math")
		}
		if tableDelimiterRe.MatchString(trimmed) {
			unsupported("tables")
		}
		if isDefinitionListLine(trimmed) {
			unsupported("definition lists")
		}
		checkBlockHTML(trimmed)

		if fenceLen, info, ok := parseFenceStart(line); ok {
			node, next := parseFencedCode(lines, i, fenceLen, info)
			nodes = append(nodes, node)
			i = next
			continue
		}

		if level, text, ok := parseATXHeading(line); ok {
			if explicitHeadingID.MatchString(text) {
				unsupported("explicit heading IDs")
			}
			children := parseInline(text)
			id := p.uniqueHeadingID(plainText(children))
			nodes = append(nodes, headingNode{
				level:    level,
				id:       id,
				children: children,
			})
			i++
			continue
		}

		if isHorizontalRule(line) {
			nodes = append(nodes, horizontalRuleNode{})
			i++
			continue
		}

		if _, ok := parseListMarker(line); ok {
			node, next := p.parseList(lines, i)
			nodes = append(nodes, node)
			i = next
			continue
		}

		var paraLines []string
		paraStart := i
		for i < len(lines) {
			l := lines[i]
			t := strings.TrimSpace(l)
			if t == "" {
				break
			}
			if i > paraStart {
				if _, _, ok := parseFenceStart(l); ok {
					break
				}
				if strings.HasPrefix(t, "~~~") {
					unsupported("tilde fenced code blocks")
				}
				if _, _, ok := parseATXHeading(l); ok {
					break
				}
				if isHorizontalRule(l) {
					break
				}
				if _, ok := parseListMarker(l); ok {
					break
				}
				if isBlockquoteLine(l) {
					unsupported("blockquotes")
				}
				if isSetextUnderline(l) {
					unsupported("setext headings")
				}
				if isDefinitionListLine(t) {
					unsupported("definition lists")
				}
				if tableDelimiterRe.MatchString(t) {
					unsupported("tables")
				}
				if footnoteDefRe.MatchString(t) {
					unsupported("footnotes")
				}
				if referenceDefRe.MatchString(t) {
					unsupported("reference links")
				}
				if strings.HasPrefix(t, "$$") {
					unsupported("math")
				}
				checkBlockHTML(t)
			}
			if strings.HasSuffix(l, "  ") {
				unsupported("hard line breaks")
			}
			if strings.HasSuffix(l, "\\") && !strings.HasSuffix(l, "\\\\") {
				unsupported("hard line breaks")
			}
			paraLines = append(paraLines, t)
			i++
		}

		text := strings.Join(paraLines, "\n")
		nodes = append(nodes, paragraphNode{
			children: parseInline(text),
		})
	}
	return nodes
}

func (p *markdownParser) uniqueHeadingID(text string) string {
	base := slugify(text)
	n := p.headingIDs[base]
	p.headingIDs[base] = n + 1
	if n == 0 {
		return base
	}
	return base + "-" + strconv.Itoa(n)
}

func (p *markdownParser) parseList(lines []string, i int) (blockNode, int) {
	first, _ := parseListMarker(lines[i])
	list := &listNode{
		ordered: first.ordered,
		start:   first.start,
	}

	for i < len(lines) {
		m, ok := parseListMarker(lines[i])
		if !ok || m.ordered != first.ordered || m.indent != first.indent {
			if strings.TrimSpace(lines[i]) == "" {
				j := i
				for j < len(lines) && strings.TrimSpace(lines[j]) == "" {
					j++
				}
				if j < len(lines) {
					if nm, ok := parseListMarker(lines[j]); ok && nm.ordered == first.ordered && nm.indent == first.indent {
						i = j
						continue
					}
				}
			}
			break
		}

		if isTaskListItem(m.content) {
			unsupported("task lists")
		}

		itemLines := []string{m.content}
		j := i + 1
		for j < len(lines) {
			line := lines[j]
			if strings.TrimSpace(line) == "" {
				itemLines = append(itemLines, "")
				j++
				continue
			}
			lead := leadingSpaces(line)
			if lead < m.contentStart {
				if nm, ok := parseListMarker(line); ok && nm.indent <= first.indent {
					break
				}
				break
			}
			itemLines = append(itemLines, line[m.contentStart:])
			j++
		}

		for len(itemLines) > 0 && strings.TrimSpace(itemLines[0]) == "" {
			itemLines = itemLines[1:]
		}
		for len(itemLines) > 0 && strings.TrimSpace(itemLines[len(itemLines)-1]) == "" {
			itemLines = itemLines[:len(itemLines)-1]
		}
		list.items = append(list.items, &listItemNode{
			children: p.parseBlocks(itemLines),
		})
		i = j
	}

	return list, i
}

func parseListMarker(line string) (listMarker, bool) {
	indent := leadingSpaces(line)
	if indent > 3 {
		return listMarker{}, false
	}
	rest := line[indent:]
	if len(rest) >= 2 && (rest[0] == '-' || rest[0] == '*' || rest[0] == '+') && (rest[1] == ' ' || rest[1] == '\t') {
		j := 1
		for j < len(rest) && (rest[j] == ' ' || rest[j] == '\t') {
			j++
		}
		return listMarker{
			indent:       indent,
			contentStart: indent + j,
			content:      rest[j:],
		}, true
	}

	digits := 0
	for digits < len(rest) && rest[digits] >= '0' && rest[digits] <= '9' {
		digits++
	}
	if digits == 0 || digits > 9 || digits >= len(rest) {
		return listMarker{}, false
	}
	if rest[digits] != '.' && rest[digits] != ')' {
		return listMarker{}, false
	}
	if digits+1 >= len(rest) || (rest[digits+1] != ' ' && rest[digits+1] != '\t') {
		return listMarker{}, false
	}
	start, _ := strconv.Atoi(rest[:digits])
	j := digits + 1
	for j < len(rest) && (rest[j] == ' ' || rest[j] == '\t') {
		j++
	}
	return listMarker{
		indent:       indent,
		ordered:      true,
		start:        start,
		contentStart: indent + j,
		content:      rest[j:],
	}, true
}

func parseFenceStart(line string) (int, string, bool) {
	if leadingSpaces(line) > 3 {
		return 0, "", false
	}
	s := strings.TrimSpace(line)
	if !strings.HasPrefix(s, "```") {
		return 0, "", false
	}
	n := 0
	for n < len(s) && s[n] == '`' {
		n++
	}
	info := strings.TrimSpace(s[n:])
	if strings.Contains(info, "`") {
		unsupported("backticks in code fence info string")
	}
	return n, info, true
}

func parseFencedCode(lines []string, i int, fenceLen int, info string) (codeBlockNode, int) {
	var codeLines []string
	j := i + 1
	for j < len(lines) {
		if isClosingFence(lines[j], fenceLen) {
			j++
			code := strings.Join(codeLines, "\n")
			if len(codeLines) > 0 {
				code += "\n"
			}
			lang := ""
			if fields := strings.Fields(info); len(fields) > 0 {
				lang = fields[0]
			}
			return codeBlockNode{lang: lang, code: code}, j
		}
		codeLines = append(codeLines, lines[j])
		j++
	}
	unsupported("unclosed fenced code block")
	return codeBlockNode{}, j
}

func isClosingFence(line string, fenceLen int) bool {
	if leadingSpaces(line) > 3 {
		return false
	}
	s := strings.TrimSpace(line)
	if len(s) < fenceLen {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] != '`' {
			return false
		}
	}
	return true
}

func parseATXHeading(line string) (int, string, bool) {
	if leadingSpaces(line) > 3 {
		return 0, "", false
	}
	s := strings.TrimLeft(line, " ")
	n := 0
	for n < len(s) && s[n] == '#' {
		n++
	}
	if n == 0 || n > 6 || n >= len(s) {
		return 0, "", false
	}
	if s[n] != ' ' && s[n] != '\t' {
		return 0, "", false
	}
	text := strings.TrimRight(s[n:], " \t")
	k := len(text)
	for k > 0 && text[k-1] == '#' {
		k--
	}
	if k < len(text) && k > 0 && (text[k-1] == ' ' || text[k-1] == '\t') {
		text = strings.TrimRight(text[:k], " \t")
	} else if k == 0 {
		text = ""
	}
	return n, strings.TrimSpace(text), true
}

func isHorizontalRule(line string) bool {
	if leadingSpaces(line) > 3 {
		return false
	}
	s := strings.TrimSpace(line)
	if len(s) < 3 {
		return false
	}
	c := s[0]
	if c != '*' && c != '-' && c != '_' {
		return false
	}
	count := 0
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			count++
			continue
		}
		if s[i] != ' ' && s[i] != '\t' {
			return false
		}
	}
	return count >= 3
}

func isSetextUnderline(line string) bool {
	if leadingSpaces(line) > 3 {
		return false
	}
	s := strings.TrimSpace(line)
	if s == "" {
		return false
	}
	c := s[0]
	if c != '=' && c != '-' {
		return false
	}
	for i := 1; i < len(s); i++ {
		if s[i] != c {
			return false
		}
	}
	return true
}

func isBlockquoteLine(line string) bool {
	rest := strings.TrimLeft(line, " ")
	if len(line)-len(rest) > 3 {
		return false
	}
	return strings.HasPrefix(rest, ">")
}

func isDefinitionListLine(s string) bool {
	return strings.HasPrefix(strings.TrimSpace(s), ": ")
}

func isTaskListItem(content string) bool {
	s := strings.TrimSpace(content)
	if len(s) < 3 || s[0] != '[' || s[2] != ']' {
		return false
	}
	return s[1] == ' ' || s[1] == 'x' || s[1] == 'X'
}

func checkBlockHTML(s string) {
	if !strings.HasPrefix(s, "<") {
		return
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "<http://") ||
		strings.HasPrefix(lower, "<https://") ||
		strings.HasPrefix(lower, "<ftp://") ||
		strings.HasPrefix(lower, "<mailto:") {
		unsupported("autolinks")
	}
	if htmlTagRe.MatchString(s) {
		unsupported("raw HTML")
	}
}

func leadingSpaces(s string) int {
	n := 0
	for n < len(s) && s[n] == ' ' {
		n++
	}
	return n
}

func slugify(s string) string {
	var b strings.Builder
	pendingDash := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			if pendingDash && b.Len() > 0 {
				b.WriteByte('-')
			}
			pendingDash = false
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		pendingDash = true
	}
	if b.Len() == 0 {
		return "empty"
	}
	return b.String()
}
