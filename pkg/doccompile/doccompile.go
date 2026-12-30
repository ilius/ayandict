package doccompile

import (
	"bytes"
	"fmt"
	stdhtml "html"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/ilius/ayandict/v3/pkg/doccompile/markdown"
	gohtml "github.com/ilius/ayandict/v3/pkg/html"
)

const (
	indexFileName = "index.html"
)

const pageCSS = `
body {
	max-width: 960px;
	margin: 0 auto;
	padding: 1rem 1.5rem 3rem;
	font-family: system-ui, -apple-system, "Segoe UI", sans-serif;
	line-height: 1.6;
	color: #24292f;
	background: #fff;
}
a { color: #0969da; }
h1, h2, h3, h4, h5, h6 { line-height: 1.25; margin-top: 1.5em; }
code {
	font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
	font-size: 0.92em;
	background: #f6f8fa;
	padding: 0.1em 0.3em;
	border-radius: 4px;
}
pre {
	background: #f6f8fa;
	padding: 1rem;
	overflow: auto;
	border-radius: 6px;
}
pre code { padding: 0; background: transparent; }
table { border-collapse: collapse; }
th, td { border: 1px solid #d0d7de; padding: 0.4rem 0.7rem; }
img {
	display: block;
	max-width: 70%;
	height: auto;
	margin: 1rem auto;
}
`

type compiledDoc struct {
	relOut string
	title  string
}

func Compile(srcRoot, outDir string) error {
	docs, err := findDocs(srcRoot)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	compiled := make([]compiledDoc, 0, len(docs))
	for _, rel := range docs {
		srcPath := filepath.Join(srcRoot, filepath.FromSlash(rel))
		relOut := replaceDocExt(rel)
		outPath := filepath.Join(outDir, filepath.FromSlash(relOut))
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}
		title, err := compileFile(srcPath, outPath)
		if err != nil {
			return err
		}
		compiled = append(compiled, compiledDoc{
			relOut: relOut,
			title:  title,
		})
	}

	sort.Slice(compiled, func(i, j int) bool {
		ri, rj := docOrder(compiled[i].relOut), docOrder(compiled[j].relOut)
		if ri != rj {
			return ri < rj
		}
		return compiled[i].relOut < compiled[j].relOut
	})

	indexHTML := renderIndex(compiled)
	return os.WriteFile(filepath.Join(outDir, indexFileName), indexHTML, 0o644)
}

func docOrder(rel string) int {
	switch rel {
	case "README.html":
		return 0
	case "doc/config.html":
		return 1
	case "doc/api.html":
		return 2
	case "doc/linux-scan-popup.html":
		return 3
	case "doc/mac-scan-popup.html":
		return 4
	case "doc/windows-scan-popup.html":
		return 5
	}
	if strings.HasPrefix(rel, "doc/releases/") {
		return 7
	}
	return 6
}

func CompileFile(srcPath, outPath string) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	_, err := compileFile(srcPath, outPath)
	return err
}

func compileFile(srcPath, outPath string) (string, error) {
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return "", err
	}

	var body []byte
	switch strings.ToLower(filepath.Ext(srcPath)) {
	case ".md", ".markdown":
		body = RenderMarkdown(data)
	case ".rst":
		body = RenderRST(data)
	default:
		return "", fmt.Errorf("unsupported document format: %s", srcPath)
	}

	body = RewriteLinks(body)
	title := extractTitle(srcPath, data)
	page := wrapHTML(title, body)
	if err := os.WriteFile(outPath, page, 0o644); err != nil {
		return "", err
	}
	return title, nil
}

func findDocs(srcRoot string) ([]string, error) {
	var docs []string

	readmePath := filepath.Join(srcRoot, "README.md")
	if info, err := os.Stat(readmePath); err == nil && !info.IsDir() {
		docs = append(docs, "README.md")
	} else if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	docDir := filepath.Join(srcRoot, "doc")
	err := filepath.WalkDir(docDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != docDir && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		switch strings.ToLower(filepath.Ext(p)) {
		case ".md", ".markdown", ".rst":
		default:
			return nil
		}
		rel, err := filepath.Rel(srcRoot, p)
		if err != nil {
			return err
		}
		docs = append(docs, filepath.ToSlash(rel))
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	sort.Strings(docs)
	return docs, nil
}

func replaceDocExt(rel string) string {
	ext := path.Ext(rel)
	if ext == "" {
		return rel + ".html"
	}
	return strings.TrimSuffix(rel, ext) + ".html"
}

func RenderMarkdown(src []byte) []byte {
	return markdown.ToHTML(replaceHTMLImages(src))
}

var htmlImgTagRe = regexp.MustCompile(`(?i)<img\b[^>]*>`)

func replaceHTMLImages(src []byte) []byte {
	text := strings.ReplaceAll(string(src), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	inFence := false
	fenceMarker := ""
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			marker := trimmed[:3]
			if !inFence {
				inFence = true
				fenceMarker = marker
			} else if marker == fenceMarker {
				inFence = false
				fenceMarker = ""
			}
			continue
		}
		if inFence {
			continue
		}
		lines[i] = htmlImgTagRe.ReplaceAllStringFunc(line, replaceHTMLImageTag)
	}
	return []byte(strings.Join(lines, "\n"))
}

func replaceHTMLImageTag(tag string) string {
	if len(tag) < len("<img>") {
		return tag
	}
	attrs := parseHTMLAttrs(tag[len("<img") : len(tag)-1])
	src := attrs["src"]
	if src == "" {
		return tag
	}
	alt := strings.ReplaceAll(attrs["alt"], "]", `\]`)
	return "![" + alt + "](" + src + ")"
}

func parseHTMLAttrs(s string) map[string]string {
	attrs := make(map[string]string)
	i := 0
	for i < len(s) {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' || s[i] == '/') {
			i++
		}
		keyStart := i
		for i < len(s) && isHTMLAttrChar(s[i]) {
			i++
		}
		if keyStart == i {
			i++
			continue
		}
		key := strings.ToLower(s[keyStart:i])
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
			i++
		}
		if i >= len(s) || s[i] != '=' {
			continue
		}
		i++
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
			i++
		}
		if i >= len(s) {
			break
		}
		if s[i] == '"' || s[i] == '\'' {
			quote := s[i]
			i++
			valStart := i
			for i < len(s) && s[i] != quote {
				i++
			}
			attrs[key] = s[valStart:i]
			if i < len(s) {
				i++
			}
			continue
		}
		valStart := i
		for i < len(s) && s[i] != ' ' && s[i] != '\t' && s[i] != '\n' && s[i] != '\r' && s[i] != '>' {
			i++
		}
		attrs[key] = s[valStart:i]
	}
	return attrs
}

func isHTMLAttrChar(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == ':' || c == '.'
}

func RenderRST(src []byte) []byte {
	return renderRST(src)
}

func RewriteLinks(src []byte) []byte {
	z := gohtml.NewTokenizer(bytes.NewReader(src))
	var out bytes.Buffer

	for {
		tt := z.Next()
		if tt == gohtml.ErrorToken {
			if err := z.Err(); err != nil && err != io.EOF {
				return src
			}
			break
		}

		raw := append([]byte(nil), z.Raw()...)
		if tt == gohtml.StartTagToken || tt == gohtml.SelfClosingTagToken {
			tok := z.Token()
			changed := false
			for i := range tok.Attr {
				if strings.EqualFold(tok.Attr[i].Key, "href") {
					newVal := rewriteHref(tok.Attr[i].Val)
					if newVal != tok.Attr[i].Val {
						tok.Attr[i].Val = newVal
						changed = true
					}
				}
			}
			if changed {
				writeStartTag(&out, tok, tt == gohtml.SelfClosingTagToken)
				continue
			}
		}
		out.Write(raw)
	}

	return out.Bytes()
}

func writeStartTag(buf *bytes.Buffer, tok gohtml.Token, selfClosing bool) {
	buf.WriteByte('<')
	buf.WriteString(tok.Data)
	for _, attr := range tok.Attr {
		buf.WriteByte(' ')
		buf.WriteString(attr.Key)
		buf.WriteString(`="`)
		buf.WriteString(stdhtml.EscapeString(attr.Val))
		buf.WriteByte('"')
	}
	if selfClosing {
		buf.WriteByte('/')
	}
	buf.WriteByte('>')
}

func rewriteHref(href string) string {
	if href == "" || strings.HasPrefix(href, "#") {
		return href
	}
	u, err := url.Parse(href)
	if err != nil {
		return href
	}
	if u.Scheme != "" || u.Host != "" {
		return href
	}
	ext := path.Ext(u.Path)
	switch strings.ToLower(ext) {
	case ".md", ".markdown", ".rst":
		u.Path = strings.TrimSuffix(u.Path, ext) + ".html"
		return u.String()
	}
	return href
}

func wrapHTML(title string, body []byte) []byte {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n")
	buf.WriteString("<html lang=\"en\">\n<head>\n")
	buf.WriteString("<meta charset=\"utf-8\">\n")
	buf.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	fmt.Fprintf(&buf, "<title>%s</title>\n", stdhtml.EscapeString(title))
	buf.WriteString("<style>")
	buf.WriteString(pageCSS)
	buf.WriteString("</style>\n</head>\n<body>\n")
	buf.Write(body)
	buf.WriteString("\n</body>\n</html>\n")
	return buf.Bytes()
}

func renderIndex(docs []compiledDoc) []byte {
	var body bytes.Buffer
	body.WriteString("<h1>AyanDict Documentation</h1>\n<ul>\n")
	for _, doc := range docs {
		href := stdhtml.EscapeString(doc.relOut)
		label := stdhtml.EscapeString(doc.relOut)
		if doc.title != "" {
			label += " - " + stdhtml.EscapeString(doc.title)
		}
		fmt.Fprintf(&body, "<li><a href=\"%s\">%s</a></li>\n", href, label)
	}
	body.WriteString("</ul>")
	return wrapHTML("AyanDict Documentation", body.Bytes())
}

func extractTitle(srcPath string, data []byte) string {
	ext := strings.ToLower(filepath.Ext(srcPath))
	switch ext {
	case ".md", ".markdown":
		for _, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "# ") {
				title := strings.TrimSpace(strings.TrimPrefix(trimmed, "# "))
				title = strings.TrimRight(title, "# ")
				if title != "" {
					return title
				}
			}
		}
	case ".rst":
		if title := firstRSTHeading(string(data)); title != "" {
			return title
		}
	}
	base := filepath.Base(srcPath)
	return strings.TrimSuffix(base, filepath.Ext(base))
}
