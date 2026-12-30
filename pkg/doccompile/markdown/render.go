package markdown

import (
	"html"
	"strconv"
	"strings"
)

func renderDocument(doc *documentNode) []byte {
	var b strings.Builder
	renderBlocks(&b, doc.children)
	return []byte(b.String())
}

func renderBlocks(b *strings.Builder, nodes []blockNode) {
	for _, n := range nodes {
		switch node := n.(type) {
		case headingNode:
			b.WriteByte('<')
			b.WriteByte('h')
			b.WriteString(strconv.Itoa(node.level))
			if node.id != "" {
				b.WriteString(` id="`)
				b.WriteString(html.EscapeString(node.id))
				b.WriteByte('"')
			}
			b.WriteByte('>')
			renderInlines(b, node.children)
			b.WriteString("</h")
			b.WriteString(strconv.Itoa(node.level))
			b.WriteString(">\n")
		case paragraphNode:
			b.WriteString("<p>")
			renderInlines(b, node.children)
			b.WriteString("</p>\n")
		case codeBlockNode:
			b.WriteString("<pre><code")
			if node.lang != "" {
				b.WriteString(` class="language-`)
				b.WriteString(html.EscapeString(node.lang))
				b.WriteByte('"')
			}
			b.WriteByte('>')
			b.WriteString(html.EscapeString(node.code))
			b.WriteString("</code></pre>\n")
		case horizontalRuleNode:
			b.WriteString("<hr>\n")
		case *listNode:
			tag := "ul"
			if node.ordered {
				tag = "ol"
			}
			b.WriteByte('<')
			b.WriteString(tag)
			if node.ordered && node.start != 1 && node.start != 0 {
				b.WriteString(` start="`)
				b.WriteString(strconv.Itoa(node.start))
				b.WriteByte('"')
			}
			b.WriteString(">\n")
			for _, item := range node.items {
				renderListItem(b, item)
			}
			b.WriteString("</")
			b.WriteString(tag)
			b.WriteString(">\n")
		}
	}
}

func renderListItem(b *strings.Builder, item *listItemNode) {
	if len(item.children) == 1 {
		if para, ok := item.children[0].(paragraphNode); ok {
			b.WriteString("<li>")
			renderInlines(b, para.children)
			b.WriteString("</li>\n")
			return
		}
	}
	b.WriteString("<li>\n")
	renderBlocks(b, item.children)
	b.WriteString("</li>\n")
}

func renderInlines(b *strings.Builder, nodes []inlineNode) {
	for _, n := range nodes {
		switch node := n.(type) {
		case textNode:
			b.WriteString(html.EscapeString(node.text))
		case codeSpanNode:
			b.WriteString("<code>")
			b.WriteString(html.EscapeString(node.text))
			b.WriteString("</code>")
		case linkNode:
			b.WriteString(`<a href="`)
			b.WriteString(html.EscapeString(node.dest))
			b.WriteString(`">`)
			renderInlines(b, node.children)
			b.WriteString("</a>")
		case imageNode:
			b.WriteString(`<img src="`)
			b.WriteString(html.EscapeString(node.src))
			b.WriteString(`" alt="`)
			b.WriteString(html.EscapeString(node.alt))
			b.WriteString(`">`)
		case strongNode:
			b.WriteString("<strong>")
			renderInlines(b, node.children)
			b.WriteString("</strong>")
		case emphNode:
			b.WriteString("<em>")
			renderInlines(b, node.children)
			b.WriteString("</em>")
		}
	}
}
