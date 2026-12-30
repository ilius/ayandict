package markdown

import "strings"

type blockNode any

type inlineNode any

type documentNode struct {
	children []blockNode
}

type headingNode struct {
	level    int
	id       string
	children []inlineNode
}

type paragraphNode struct {
	children []inlineNode
}

type codeBlockNode struct {
	lang string
	code string
}

type horizontalRuleNode struct{}

type listNode struct {
	ordered bool
	start   int
	items   []*listItemNode
}

type listItemNode struct {
	children []blockNode
}

type textNode struct {
	text string
}

type codeSpanNode struct {
	text string
}

type linkNode struct {
	dest     string
	children []inlineNode
}

type imageNode struct {
	src string
	alt string
}

type strongNode struct {
	children []inlineNode
}

type emphNode struct {
	children []inlineNode
}

func unsupported(feature string) {
	panic("markdown: unsupported feature: " + feature)
}

func ToHTML(src []byte) []byte {
	text := strings.ReplaceAll(string(src), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")

	p := markdownParser{
		headingIDs: make(map[string]int),
	}
	doc := &documentNode{
		children: p.parseBlocks(lines),
	}
	return renderDocument(doc)
}
