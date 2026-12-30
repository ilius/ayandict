package doccompile

import (
	"bytes"
	stdhtml "html"
	"strings"
	"unicode"
)

var rstHeadingLevels = map[rune]int{
	'=':  1,
	'-':  2,
	'~':  3,
	'^':  4,
	'"':  5,
	'\'': 6,
	'*':  7,
	'+':  8,
	'#':  9,
}

func renderRST(src []byte) []byte {
	text := strings.ReplaceAll(string(src), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")

	var out bytes.Buffer
	for i := 0; i < len(lines); {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			i++
			continue
		}

		if i+1 < len(lines) && isRSTUnderline(lines[i+1]) {
			underline := strings.TrimSpace(lines[i+1])
			char := []rune(underline)[0]
			level, ok := rstHeadingLevels[char]
			if !ok {
				level = 6
			}
			id := rstHeadingID(trimmed)
			out.WriteString("<h")
			out.WriteByte(byte('0' + level))
			if id != "" {
				out.WriteString(` id="`)
				out.WriteString(stdhtml.EscapeString(id))
				out.WriteByte('"')
			}
			out.WriteByte('>')
			out.WriteString(renderRSTInline(trimmed))
			out.WriteString("</h")
			out.WriteByte(byte('0' + level))
			out.WriteString(">\n")
			i += 2
			continue
		}

		if isRSTBullet(trimmed) {
			out.WriteString("<ul>\n")
			for i < len(lines) {
				item := strings.TrimSpace(lines[i])
				if !isRSTBullet(item) {
					break
				}
				content := strings.TrimSpace(item[2:])
				out.WriteString("<li>")
				out.WriteString(renderRSTInline(content))
				out.WriteString("</li>\n")
				i++
			}
			out.WriteString("</ul>\n")
			continue
		}

		var para []string
		for i < len(lines) {
			line := strings.TrimSpace(lines[i])
			if line == "" {
				break
			}
			if i+1 < len(lines) && isRSTUnderline(lines[i+1]) {
				break
			}
			if isRSTBullet(line) {
				break
			}
			para = append(para, line)
			i++
		}
		if len(para) > 0 {
			out.WriteString("<p>")
			out.WriteString(renderRSTInline(strings.Join(para, " ")))
			out.WriteString("</p>\n")
		}
	}
	return out.Bytes()
}

func isRSTUnderline(s string) bool {
	trimmed := strings.TrimSpace(s)
	if len(trimmed) < 3 {
		return false
	}
	runes := []rune(trimmed)
	r0 := runes[0]
	if unicode.IsLetter(r0) || unicode.IsNumber(r0) || unicode.IsSpace(r0) {
		return false
	}
	for _, r := range runes[1:] {
		if r != r0 {
			return false
		}
	}
	return true
}

func isRSTBullet(s string) bool {
	if len(s) < 2 {
		return false
	}
	if s[0] != '-' && s[0] != '*' && s[0] != '+' {
		return false
	}
	return s[1] == ' ' || s[1] == '\t'
}

func renderRSTInline(s string) string {
	var out strings.Builder
	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], "``") {
			if j := strings.Index(s[i+2:], "``"); j >= 0 {
				content := s[i+2 : i+2+j]
				out.WriteString("<code>")
				out.WriteString(stdhtml.EscapeString(content))
				out.WriteString("</code>")
				i += 2 + j + 2
				continue
			}
		}

		if s[i] == '`' {
			if j := strings.Index(s[i+1:], "`_"); j >= 0 {
				inner := s[i+1 : i+1+j]
				label, target := parseRSTLink(inner)
				if target == "" {
					target = "#" + rstHeadingID(label)
				}
				out.WriteString(`<a href="`)
				out.WriteString(stdhtml.EscapeString(target))
				out.WriteString(`">`)
				out.WriteString(renderRSTInline(label))
				out.WriteString("</a>")
				i += 1 + j + 2
				if i < len(s) && s[i] == '_' {
					i++
				}
				continue
			}
		}

		if strings.HasPrefix(s[i:], "**") {
			if j := strings.Index(s[i+2:], "**"); j > 0 {
				content := s[i+2 : i+2+j]
				out.WriteString("<strong>")
				out.WriteString(renderRSTInline(content))
				out.WriteString("</strong>")
				i += 2 + j + 2
				continue
			}
		}

		if s[i] == '*' {
			if j := strings.IndexByte(s[i+1:], '*'); j > 0 {
				content := s[i+1 : i+1+j]
				out.WriteString("<em>")
				out.WriteString(renderRSTInline(content))
				out.WriteString("</em>")
				i += 1 + j + 1
				continue
			}
		}

		start := i
		i++
		for i < len(s) && s[i] != '`' && s[i] != '*' {
			i++
		}
		out.WriteString(stdhtml.EscapeString(s[start:i]))
	}
	return out.String()
}

func parseRSTLink(s string) (string, string) {
	trimmed := strings.TrimSpace(s)
	if strings.HasSuffix(trimmed, ">") {
		if k := strings.LastIndex(trimmed, "<"); k >= 0 {
			label := strings.TrimSpace(trimmed[:k])
			target := strings.TrimSpace(trimmed[k+1 : len(trimmed)-1])
			if target != "" {
				return label, target
			}
		}
	}
	return trimmed, ""
}

func rstPlainText(s string) string {
	replacer := strings.NewReplacer("``", "", "`", "", "**", "", "*", "")
	return strings.TrimSpace(replacer.Replace(s))
}

func rstHeadingID(s string) string {
	text := strings.ToLower(rstPlainText(s))
	var out strings.Builder
	pendingDash := false
	for _, r := range text {
		switch {
		case unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' || r == '.':
			if pendingDash && out.Len() > 0 {
				out.WriteByte('-')
			}
			pendingDash = false
			out.WriteRune(r)
		default:
			pendingDash = true
		}
	}
	return out.String()
}

func firstRSTHeading(src string) string {
	text := strings.ReplaceAll(src, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	for i := 0; i+1 < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			continue
		}
		if isRSTUnderline(lines[i+1]) {
			return rstPlainText(trimmed)
		}
	}
	return ""
}
