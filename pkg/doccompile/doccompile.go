package doccompile

import (
	"bytes"
	"errors"
	"fmt"
	stdhtml "html"
	"io"
	"io/fs"
	"log/slog"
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
:root {
	color-scheme: light;
	--bg: #ffffff;
	--text: #24292f;
	--link: #0969da;
	--code-bg: #f6f8fa;
	--border: #d0d7de;
	--button-bg: #eef1f5;
	--button-text: #5c6570;
	--button-border: #d0d7de;
	--button-hover: #0969da;
}
@media (prefers-color-scheme: dark) {
	:root:not([data-theme="light"]) {
		color-scheme: dark;
		--bg: #0f1115;
		--text: #e6eaf0;
		--link: #7aa2ff;
		--code-bg: #1b2130;
		--border: #2b3444;
		--button-bg: #1b2130;
		--button-text: #98a2b3;
		--button-border: #2b3444;
		--button-hover: #9bbaff;
	}
}
:root[data-theme="dark"] {
	color-scheme: dark;
	--bg: #0f1115;
	--text: #e6eaf0;
	--link: #7aa2ff;
	--code-bg: #1b2130;
	--border: #2b3444;
	--button-bg: #1b2130;
	--button-text: #98a2b3;
	--button-border: #2b3444;
	--button-hover: #9bbaff;
}
body {
	max-width: 960px;
	margin: 0 auto;
	padding: 1rem 1.5rem 3rem;
	font-family: system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial, "Noto Sans", sans-serif;
	line-height: 1.6;
	color: var(--text);
	background: var(--bg);
}
a { color: var(--link); }
h1, h2, h3, h4, h5, h6 { line-height: 1.25; margin-top: 1.5em; }
code {
	font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
	font-size: 0.92em;
	background: var(--code-bg);
	padding: 0.1em 0.3em;
	border-radius: 4px;
}
pre {
	background: var(--code-bg);
	padding: 1rem;
	overflow: auto;
	border-radius: 6px;
}
pre code { padding: 0; background: transparent; }
table { border-collapse: collapse; }
th, td { border: 1px solid var(--border); padding: 0.4rem 0.7rem; }
img {
	display: block;
	max-width: 70%;
	height: auto;
	margin: 1rem auto;
}
#back-to-index {
	display: inline-block;
	margin-bottom: 1rem;
	font-size: 0.875rem;
}
#theme-toggle {
	position: fixed;
	top: 1rem;
	right: 1rem;
	z-index: 10;
	padding: 0.35rem 0.65rem;
	border: 1px solid var(--button-border);
	border-radius: 999px;
	background: var(--button-bg);
	color: var(--button-text);
	font: inherit;
	font-size: 0.8125rem;
	cursor: pointer;
	transition: background-color 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}
#theme-toggle:hover {
	color: var(--button-hover);
	border-color: var(--button-hover);
}
#theme-toggle:focus-visible {
	outline: 2px solid var(--button-hover);
	outline-offset: 2px;
}
@media print {
	#back-to-index {
	display: inline-block;
	margin-bottom: 1rem;
	font-size: 0.875rem;
}
#theme-toggle { display: none; }
}
`

const themeHeadJS = `
(function () {
	try {
		var theme = localStorage.getItem("ayandict.theme");
		if (theme === "light" || theme === "dark") {
			document.documentElement.dataset.theme = theme;
		}
	} catch (_) {}
})();
`

const themeButtonHTML = `<button id="theme-toggle" type="button" aria-label="Switch to dark theme" title="Switch to dark theme">Dark</button>`

const themeBodyJS = `
(function () {
	var STORAGE_KEY = "ayandict.theme";
	var button = document.getElementById("theme-toggle");
	var media = window.matchMedia("(prefers-color-scheme: dark)");

	function storedTheme() {
		try {
			var value = localStorage.getItem(STORAGE_KEY);
			return value === "light" || value === "dark" ? value : null;
		} catch (_) {
			return null;
		}
	}

	function resolvedTheme() {
		return document.documentElement.dataset.theme || (media.matches ? "dark" : "light");
	}

	function updateButton() {
		if (!button) {
			return;
		}
		var next = resolvedTheme() === "dark" ? "light" : "dark";
		button.textContent = next === "dark" ? "Dark" : "Light";
		button.setAttribute("aria-label", "Switch to " + next + " theme");
		button.title = "Switch to " + next + " theme";
	}

	if (button) {
		button.addEventListener("click", function () {
			var next = resolvedTheme() === "dark" ? "light" : "dark";
			document.documentElement.dataset.theme = next;
			try {
				localStorage.setItem(STORAGE_KEY, next);
			} catch (_) {}
			updateButton();
		});
	}

	if (typeof media.addEventListener === "function") {
		media.addEventListener("change", function () {
			if (!storedTheme()) {
				updateButton();
			}
		});
	}

	updateButton();
})();
`

type IndexEntry struct {
	RelOut string
	Title  string
}

func Compile(srcPath string, data []byte) (string, []byte, error) {
	var body []byte
	switch strings.ToLower(filepath.Ext(srcPath)) {
	case ".md", ".markdown":
		body = RenderMarkdown(data)
	case ".rst":
		body = RenderRST(data)
	default:
		return "", nil, fmt.Errorf("unsupported document format: %s", srcPath)
	}

	body = RewriteLinks(body)
	title := extractTitle(srcPath, data)
	page := wrapHTML(title, body, indexHref(srcPath))
	return title, page, nil
}

func CompileFS(srcFS fs.FS, outDir string) error {
	docs, err := findDocsFS(srcFS)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	compiled := make([]IndexEntry, 0, len(docs))
	for _, rel := range docs {
		data, err := fs.ReadFile(srcFS, rel)
		if err != nil {
			return err
		}
		relOut := replaceDocExt(rel)
		outPath := filepath.Join(outDir, filepath.FromSlash(relOut))
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}
		title, page, err := Compile(rel, data)
		if err != nil {
			return err
		}
		if err := os.WriteFile(outPath, page, 0o644); err != nil {
			return err
		}
		slog.Debug("Compiled doc", "out_path", outPath)
		compiled = append(compiled, IndexEntry{
			RelOut: relOut,
			Title:  title,
		})
	}

	sort.Slice(compiled, func(i, j int) bool {
		ri, rj := docOrder(compiled[i].RelOut), docOrder(compiled[j].RelOut)
		if ri != rj {
			return ri < rj
		}
		return compiled[i].RelOut < compiled[j].RelOut
	})

	indexHTML := RenderIndex(compiled)
	return os.WriteFile(filepath.Join(outDir, indexFileName), indexHTML, 0o644)
}

func findDocsFS(srcFS fs.FS) ([]string, error) {
	var docs []string

	if _, err := fs.Stat(srcFS, "README.md"); err == nil {
		docs = append(docs, "README.md")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	err := fs.WalkDir(srcFS, "doc", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != "doc" && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		switch strings.ToLower(path.Ext(p)) {
		case ".md", ".markdown", ".rst":
		default:
			return nil
		}
		docs = append(docs, p)
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	sort.Strings(docs)
	return docs, nil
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
	case "ARCHITECTURE.html":
		return 6
	}
	if strings.HasPrefix(rel, "doc/releases/") {
		return 8
	}
	return 7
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

func indexHref(srcPath string) string {
	relOut := replaceDocExt(path.Clean(filepath.ToSlash(srcPath)))
	dir := path.Dir(relOut)
	if dir == "." {
		return indexFileName
	}
	depth := strings.Count(dir, "/") + 1
	return strings.Repeat("../", depth) + indexFileName
}

func wrapHTML(title string, body []byte, backHref string) []byte {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n")
	buf.WriteString("<html lang=\"en\">\n<head>\n")
	buf.WriteString("<meta charset=\"utf-8\">\n")
	buf.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	buf.WriteString("<meta name=\"color-scheme\" content=\"light dark\">\n")
	fmt.Fprintf(&buf, "<title>%s</title>\n", stdhtml.EscapeString(title))
	buf.WriteString("<script>")
	buf.WriteString(themeHeadJS)
	buf.WriteString("</script>\n")
	buf.WriteString("<style>")
	buf.WriteString(pageCSS)
	buf.WriteString("</style>\n</head>\n<body>\n")
	buf.WriteString(themeButtonHTML)
	buf.WriteByte('\n')
	if backHref != "" {
		fmt.Fprintf(&buf, "<nav id=\"back-to-index\"><a href=\"%s\">&larr; Back to index</a></nav>\n", stdhtml.EscapeString(backHref))
	}
	buf.Write(body)
	buf.WriteString("\n<script>")
	buf.WriteString(themeBodyJS)
	buf.WriteString("</script>\n</body>\n</html>\n")
	return buf.Bytes()
}

func RenderIndex(docs []IndexEntry) []byte {
	var body bytes.Buffer
	body.WriteString("<h1>AyanDict Documentation</h1>\n<ul>\n")
	for _, doc := range docs {
		href := stdhtml.EscapeString(doc.RelOut)
		label := stdhtml.EscapeString(doc.RelOut)
		if doc.Title != "" {
			label += " - " + stdhtml.EscapeString(doc.Title)
		}
		fmt.Fprintf(&body, "<li><a href=\"%s\">%s</a></li>\n", href, label)
	}
	body.WriteString("</ul>")
	return wrapHTML("AyanDict Documentation", body.Bytes(), "")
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
