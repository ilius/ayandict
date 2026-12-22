package xdxf

import (
	"encoding/xml"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"unicode"
)

const (
	xmlNamespace = "http://www.w3.org/XML/1998/namespace"
	xmlLangKey   = "{http://www.w3.org/XML/1998/namespace}lang"
)

var (
	blockTags = map[string]bool{
		"k":          true,
		"def":        true,
		"ex":         true,
		"blockquote": true,
		"sr":         true,
		"tr":         true,
		"br":         true,
		"div":        true,
	}

	spaceNewlineTags = map[string]bool{
		"ex":      true,
		"deftext": true,
		"categ":   true,
		"iref":    true,
	}

	badgeClasses = map[string]bool{
		"usage": true,
		"label": true,
	}

	openHTML = map[string]string{
		"u":          "<u>",
		"i":          "<i>",
		"b":          "<b>",
		"sub":        "<sub>",
		"sup":        "<sup>",
		"tt":         "<tt>",
		"big":        "<big>",
		"small":      "<small>",
		"blockquote": `<div class="m">`,
		"sr":         `<div class="sr">`,
		"k":          `<div class="k"><b>`,
		"mrkd":       `<span class="mrkd"><b>`,
		"pos":        `<span class="pos"><font color="green"><i>`,
		"abr":        `<span class="abr"><font color="green"><i>`,
		"co":         `<span class="co">(`,
		"abbr":       "<i>",
		"categ":      `<span style="background-color: green;">`,
		"span":       "<span>",
		"div":        "<div>",
		"ex_orig":    "<i>",
		"ex_tran":    "<i>",
		"ex_transl":  "<i>",
		"gr":         `<font color="green">`,
		"opt":        " (",
		"tr":         "[",
		"br":         "<br/>",
	}

	closeHTML = map[string]string{
		"u":          "</u>",
		"i":          "</i>",
		"b":          "</b>",
		"sub":        "</sub>",
		"sup":        "</sup>",
		"tt":         "</tt>",
		"big":        "</big>",
		"small":      "</small>",
		"blockquote": "</div>",
		"sr":         "</div>",
		"ex":         "</div>",
		"k":          "</b></div>",
		"mrkd":       "</b></span>",
		"pos":        "</i></font></span>",
		"abr":        "</i></font></span>",
		"co":         ")</span>",
		"abbr":       "</i>",
		"categ":      "</span>",
		"span":       "</span>",
		"div":        "</div>",
		"ex_orig":    "</i>",
		"ex_tran":    "</i>",
		"ex_transl":  "</i>",
		"gr":         "</font>",
		"opt":        ")",
		"tr":         "]<br/>",
	}
)

type Config struct {
	AutoRTL        bool
	ExamplePadding int
	PronColor      string
	GramColor      string
	UsageColor     string
	LabelColor     string
}

func DefaultConfig() Config {
	return Config{
		AutoRTL:        true,
		ExamplePadding: 10,
		PronColor:      "gray",
		GramColor:      "green",
		UsageColor:     "green",
		LabelColor:     "darkblue",
	}
}

type Transformer struct {
	autoRTL        bool
	examplePadding int
	pronColor      string
	gramColor      string
	usageColor     string
	labelColor     string

	out    strings.Builder
	stack  []stackItem
	buf    string
	bufSet bool
}

func NewTransformer(conf Config) *Transformer {
	return &Transformer{
		autoRTL:        conf.AutoRTL,
		examplePadding: conf.ExamplePadding,
		pronColor:      conf.PronColor,
		gramColor:      conf.GramColor,
		usageColor:     conf.UsageColor,
		labelColor:     conf.LabelColor,
	}
}

type attribute struct {
	key   string
	value string
}

type xmlNode struct {
	tag      string
	attrs    []attribute
	attrMap  map[string]string
	children []*xmlNode
	text     string
	tail     string
}

type stackItem struct {
	tag             string
	lastBlock       bool
	payload         string
	refAttrs        map[string]string
	isRef           bool
	isBadge         bool
	childDefsInList bool
}

func parseInner(inner string) (*xmlNode, error) {
	decoder := xml.NewDecoder(strings.NewReader("<ar>" + inner + "</ar>"))
	var root *xmlNode
	var stack []*xmlNode

	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			node := &xmlNode{
				tag:     t.Name.Local,
				attrMap: map[string]string{},
			}
			for _, a := range t.Attr {
				if a.Name.Space == "xmlns" || (a.Name.Space == "" && a.Name.Local == "xmlns") {
					continue
				}
				key := a.Name.Local
				if a.Name.Space != "" {
					key = "{" + a.Name.Space + "}" + a.Name.Local
				}
				node.attrs = append(node.attrs, attribute{key: key, value: a.Value})
				node.attrMap[key] = a.Value
			}
			if len(stack) == 0 {
				if root != nil {
					return nil, fmt.Errorf("multiple root elements")
				}
				root = node
			} else {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, node)
			}
			stack = append(stack, node)
		case xml.EndElement:
			if len(stack) == 0 {
				return nil, fmt.Errorf("unexpected end element %q", t.Name.Local)
			}
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) == 0 {
				continue
			}
			parent := stack[len(stack)-1]
			if len(parent.children) == 0 {
				parent.text += string(t)
			} else {
				last := parent.children[len(parent.children)-1]
				last.tail += string(t)
			}
		}
	}
	if root == nil || len(stack) != 0 {
		return nil, fmt.Errorf("incomplete XML document")
	}
	return root, nil
}

func escapeText(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	return s
}

func quoteAttr(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, "\n", "&#10;")
	s = strings.ReplaceAll(s, "\r", "&#13;")
	s = strings.ReplaceAll(s, "\t", "&#9;")
	if strings.Contains(s, `"`) {
		if strings.Contains(s, "'") {
			return `"` + strings.ReplaceAll(s, `"`, "&quot;") + `"`
		}
		return "'" + s + "'"
	}
	return `"` + s + `"`
}

func urlEncode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 0x21 && c <= 0x7e {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}

func withAttrs(open string, attrStr string) string {
	if attrStr == "" {
		return open
	}
	if strings.HasSuffix(open, "/>") {
		return open[:len(open)-2] + attrStr + "/>"
	}
	if strings.HasSuffix(open, ">") {
		return open[:len(open)-1] + attrStr + ">"
	}
	return open
}

func attrValue(attrs map[string]string, key string) (string, bool) {
	value, ok := attrs[key]
	return value, ok
}

func stripEntryLinks(s string) string {
	s = strings.ReplaceAll(s, "entry://", "")
	s = strings.ReplaceAll(s, "bword://", "")
	return s
}

func (tr *Transformer) langAttrs(attrs map[string]string) string {
	lang := ""
	if value, ok := attrs[xmlLangKey]; ok && value != "" {
		lang = value
	} else if value, ok := attrs["lang"]; ok && value != "" {
		lang = value
	}
	direction := attrs["dir"]
	result := ""
	if lang != "" {
		result = " lang=" + quoteAttr(lang)
		if direction == "" && tr.autoRTL {
			if dir, ok := langDirection(lang); ok {
				direction = dir
			}
		}
	}
	if direction != "" {
		result += " dir=" + quoteAttr(direction)
	}
	return result
}

func (tr *Transformer) writeSep(parentTag string) {
	if spaceNewlineTags[parentTag] {
		tr.out.WriteString(" ")
	} else {
		tr.out.WriteString("<br/>")
	}
}

func (tr *Transformer) onText(text string) {
	item := &tr.stack[len(tr.stack)-1]
	if item.lastBlock {
		if item.isBadge {
			text = strings.TrimLeft(text, "\r\n")
		} else {
			text = strings.TrimLeftFunc(text, unicode.IsSpace)
		}
	}
	if strings.HasPrefix(text, "\n") {
		tr.writeSep(item.tag)
		text = strings.TrimLeft(text, "\n")
	}
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		if line == "" {
			continue
		}
		if index > 0 {
			tr.writeSep(item.tag)
		}
		if tr.bufSet {
			tr.buf += line
		} else {
			tr.out.WriteString(escapeText(line))
		}
	}
	item.lastBlock = false
}

func (tr *Transformer) onDefStart(node *xmlNode) {
	var parent *stackItem
	if len(tr.stack) > 0 {
		parent = &tr.stack[len(tr.stack)-1]
	}
	nestedCount := 0
	hasDeftext := false
	for _, child := range node.children {
		switch child.tag {
		case "def":
			nestedCount++
		case "deftext":
			hasDeftext = true
		}
	}
	listTag := "ol"
	if nestedCount == 2 {
		listTag = "ul"
	}
	attrStr := tr.langAttrs(node.attrMap)
	parentTag := ""
	parentInList := false
	if parent != nil {
		parentTag = parent.tag
		parentInList = parent.childDefsInList
	}

	var open, close string
	switch {
	case parentTag == "ar" || parentTag == "div":
		if nestedCount > 1 {
			open = "<" + listTag + attrStr + ">"
			close = "</" + listTag + ">"
		} else {
			open = "<div" + attrStr + ">"
			close = "</div>"
		}
	case parentTag == "def":
		wrapper := "div"
		if parentInList {
			wrapper = "li"
		}
		if hasDeftext || nestedCount <= 1 {
			open = "<" + wrapper + attrStr + ">"
			close = "</" + wrapper + ">"
		} else {
			open = "<" + wrapper + attrStr + "><" + listTag + ">"
			close = "</" + listTag + "></" + wrapper + ">"
		}
	default:
		if !hasDeftext && nestedCount > 1 {
			open = "<li" + attrStr + "><" + listTag + ">"
			close = "</" + listTag + "></li>"
		} else {
			open = "<li" + attrStr + ">"
			close = "</li>"
		}
	}

	tr.out.WriteString(open)
	tr.stack = append(tr.stack, stackItem{
		tag:             "def",
		lastBlock:       true,
		payload:         close,
		childDefsInList: nestedCount > 1,
	})
}

func (tr *Transformer) onStart(node *xmlNode) {
	tag := node.tag
	attrs := node.attrMap
	switch {
	case tag == "kref" || tag == "iref":
		tr.stack = append(tr.stack, stackItem{
			tag:       tag,
			lastBlock: false,
			refAttrs:  attrs,
			isRef:     true,
		})
		tr.buf = ""
		tr.bufSet = true
	case tag == "def":
		tr.onDefStart(node)
	case tag == "ex":
		open := fmt.Sprintf(
			`<div class="example" style="padding: %dpx 0px;">`,
			tr.examplePadding,
		)
		tr.out.WriteString(withAttrs(open, tr.langAttrs(attrs)))
		tr.stack = append(tr.stack, stackItem{
			tag:       tag,
			lastBlock: true,
			payload:   "</div>",
		})
	case tag == "c":
		cssClass := attrs["class"]
		var open, close string
		isBadge := badgeClasses[cssClass]
		if isBadge {
			background := ""
			switch cssClass {
			case "usage":
				background = tr.usageColor
			case "label":
				background = tr.labelColor
			}
			if background == "" {
				background = attrs["c"]
			}
			if background == "" {
				background = "transparent"
			}
			open = fmt.Sprintf(
				`<span class="%s" style="color:white;background:%s;padding-left:3px;padding-right:3px;border-radius:0.5ex;">`,
				cssClass, background,
			)
			close = "</span>"
		} else {
			color, ok := attrValue(attrs, "c")
			if !ok {
				color = tr.gramColor
			}
			open = `<font color="` + color + `">`
			close = "</font>"
		}
		tr.out.WriteString(withAttrs(open, tr.langAttrs(attrs)))
		tr.stack = append(tr.stack, stackItem{
			tag:       tag,
			lastBlock: true,
			payload:   close,
			isBadge:   isBadge,
		})
	case tag == "tr":
		var open, close string
		if tr.pronColor != "" {
			open = `/<font color="` + tr.pronColor + `">`
			close = "</font>/<br/>"
		} else {
			open = "/"
			close = "/<br/>"
		}
		tr.out.WriteString(withAttrs(open, tr.langAttrs(attrs)))
		tr.stack = append(tr.stack, stackItem{
			tag:       tag,
			lastBlock: true,
			payload:   close,
		})
	case tag == "img":
		var attrStr strings.Builder
		for _, a := range node.attrs {
			if a.key == xmlLangKey {
				continue
			}
			attrStr.WriteString(" ")
			attrStr.WriteString(a.key)
			attrStr.WriteString("=")
			attrStr.WriteString(quoteAttr(a.value))
		}
		open := withAttrs("<img"+attrStr.String()+"/>", tr.langAttrs(attrs))
		tr.out.WriteString(open)
		tr.stack = append(tr.stack, stackItem{
			tag:       tag,
			lastBlock: false,
		})
	case tag == "nu" || tag == "rref":
		tr.stack = append(tr.stack, stackItem{
			tag:       tag,
			lastBlock: false,
		})
	default:
		open, ok := openHTML[tag]
		if ok {
			if tag == "pos" || tag == "abr" || tag == "gr" || tag == "categ" {
				open = strings.ReplaceAll(open, "green", tr.gramColor)
			}
			open = withAttrs(open, tr.langAttrs(attrs))
			tr.out.WriteString(open)
		}
		tr.stack = append(tr.stack, stackItem{
			tag:       tag,
			lastBlock: true,
			payload:   closeHTML[tag],
		})
	}
}

func (tr *Transformer) onEnd() {
	item := tr.stack[len(tr.stack)-1]
	tr.stack = tr.stack[:len(tr.stack)-1]

	var isBlock bool
	if item.isRef {
		buf := tr.buf
		tr.buf = ""
		tr.bufSet = false
		langAttrs := tr.langAttrs(item.refAttrs)
		if item.tag == "kref" {
			if buf == "" {
				slog.Warn("kref with no text")
			}
			href := ""
			if value, ok := item.refAttrs["k"]; ok {
				href = value
			} else {
				href = buf
			}
			href = stripEntryLinks(href)
			tr.out.WriteString(
				`<a class="kref" href=` + quoteAttr("entry://"+urlEncode(href)) +
					langAttrs + `>` + escapeText(buf) + `</a>`,
			)
		} else {
			href := ""
			if value, ok := item.refAttrs["href"]; ok {
				href = value
			} else {
				href = buf
			}
			href = urlEncode(href)
			if strings.HasSuffix(href, ".mp3") ||
				strings.HasSuffix(href, ".wav") ||
				strings.HasSuffix(href, ".aac") ||
				strings.HasSuffix(href, ".ogg") {
				tr.out.WriteString(
					`<a class="iref" href=` + quoteAttr(href) + langAttrs + `>🔊</a>`,
				)
			} else {
				tr.out.WriteString(
					`<a class="iref" href=` + quoteAttr(href) + langAttrs +
						`>` + escapeText(buf) + `</a>`,
				)
			}
		}
		isBlock = false
	} else {
		if item.payload != "" {
			tr.out.WriteString(item.payload)
		}
		isBlock = blockTags[item.tag]
	}
	if len(tr.stack) > 0 {
		tr.stack[len(tr.stack)-1].lastBlock = isBlock
	}
}

func (tr *Transformer) walk(node *xmlNode) {
	tr.onStart(node)
	if node.text != "" {
		tr.onText(node.text)
	}
	for i, child := range node.children {
		tr.walk(child)
		if child.tail == "" {
			continue
		}
		if i == len(node.children)-1 &&
			strings.TrimSpace(child.tail) == "" &&
			strings.Contains(child.tail, "\n") {
			continue
		}
		tr.onText(child.tail)
	}
	tr.onEnd()
}

func (tr *Transformer) TransformByInnerString(inner string) string {
	root, err := parseInner(inner)
	if err != nil {
		slog.Error("ignoring bad xdxf", "err", err, "xdxf", inner)
		return inner
	}
	tr.out.Reset()
	tr.stack = tr.stack[:0]
	tr.buf = ""
	tr.bufSet = false
	tr.walk(root)
	return `<div class="article">` + tr.out.String() + "</div>"
}

func langDirection(lang string) (string, bool) {
	code := strings.ToLower(strings.SplitN(lang, "-", 2)[0])
	if _, ok := knownLangCodes[code]; !ok {
		return "", false
	}
	if _, ok := rtlLangCodes[code]; ok {
		return "rtl", true
	}
	return "ltr", true
}
