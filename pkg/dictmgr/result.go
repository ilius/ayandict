package dictmgr

import (
	"bytes"
	"fmt"
	std_html "html"

	common "codeberg.org/ilius/go-dict-commons"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/dictmgr/internal/dicts"
	"github.com/ilius/ayandict/v3/pkg/xdxf"
)

func NewSearchResult(
	res *common.SearchResultLow,
	dic common.Dictionary,
	conf *config.Config,
	flags uint32,
) *SearchResult {
	return &SearchResult{
		SearchResultLow: res,

		proc: NewDictProcessor(dic, conf, flags),
	}
}

type SearchResult struct {
	*common.SearchResultLow
	proc   *DictProcessor
	hDefis []string
}

func (r *SearchResult) DictName() string {
	return r.proc.DictName()
}

func (r *SearchResult) DictKey() string {
	return dicts.DictKey(r.proc.Dictionary)
}

func ResultDictKey(res common.SearchResultIface) string {
	if r, ok := res.(interface{ DictKey() string }); ok {
		return r.DictKey()
	}
	return res.DictName()
}

func (r *SearchResult) ResourceDir() string {
	return r.proc.ResourceDir()
}

func (r *SearchResult) materialize() {
	if r.SearchResultLow.Items == nil {
		return
	}
	items := r.SearchResultLow.Items()
	r.SearchResultLow.Items = func() []*common.SearchResultItem {
		return items
	}
}

func (r *SearchResult) DefinitionsHTML() []string {
	if r.hDefis != nil {
		return r.hDefis
	}
	definitions := []string{}
	for _, item := range r.Items() {
		switch item.Type {
		case 'h':
			itemDefi := string(item.Data)
			itemDefi = r.proc.FixDefiHTML(itemDefi)
			definitions = append(definitions, itemDefi+"<br/>\n")
			continue
		case 'x':
			data := bytes.TrimRight(item.Data, "\x00")
			tr := xdxf.NewTransformer(xdxf.Config{
				AutoRTL:        r.proc.conf.XDXFAutoRTL,
				ExamplePadding: r.proc.conf.XDXFExamplePadding,
				PronColor:      r.proc.conf.XDXFPronColor,
				GramColor:      r.proc.conf.XDXFGramColor,
				UsageColor:     r.proc.conf.XDXFUsageColor,
				LabelColor:     r.proc.conf.XDXFLabelColor,
			})
			itemDefi := tr.TransformByInnerString(string(data))
			itemDefi = r.proc.FixDefiHTML(itemDefi)
			definitions = append(definitions, itemDefi+"<br/>\n")
			continue
		}
		definitions = append(definitions, fmt.Sprintf(
			"<pre>%s</pre>\n<br/>\n",
			std_html.EscapeString(string(item.Data)),
		))
	}
	r.hDefis = definitions
	return definitions
}
