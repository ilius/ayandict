package headerlib

import (
	"bytes"
	"html"
	"sync"

	commons "codeberg.org/ilius/go-dict-commons"
	template "github.com/ilius/ayandict/v3/internal/tmpl/html"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/dictmgr"
	"github.com/ilius/ayandict/v3/pkg/wordwrap"
)

type HeaderTemplateInput struct {
	Terms     []string
	Term      string
	DictName  string
	Score     uint8
	ShowTerms bool
}

func NewHeaderTemplate() *template.Template {
	return template.New("header").Funcs(template.FuncMap{
		"wrapterms": func(terms []string, limit int) [][]string {
			return wordwrap.WordWrapByWords(
				terms, // words
				limit,
				" ", // trimLeft
				" ", // trimRight
			)
		},
	})
}

var (
	defaultHeaderTemplateOnce sync.Once
	defaultHeaderTemplateTpl  *template.Template
)

func DefaultHeaderTemplate() *template.Template {
	defaultHeaderTemplateOnce.Do(func() {
		defaultHeaderTemplateTpl = template.Must(
			NewHeaderTemplate().Parse(config.Default().HeaderTemplate),
		)
	})
	return defaultHeaderTemplateTpl
}

func LoadHeaderTemplate(conf *config.Config) (*template.Template, error) {
	// slog.Info("Parsing:", conf.HeaderTemplate)
	tpl, err := NewHeaderTemplate().Parse(conf.HeaderTemplate)
	if err != nil {
		return nil, err
	}
	return tpl, nil
}

func GetHeader(
	headerTpl *template.Template,
	res commons.SearchResultIface,
	maxTermsTextLength int,
) (string, error) {
	if headerTpl == nil {
		headerTpl = DefaultHeaderTemplate()
	}
	if res == nil {
		return "", nil
	}
	terms := res.Terms()
	termsJoined, termsCount := joinWithMaxLen(
		terms,              // strs
		" | ",              // sep
		maxTermsTextLength, // maxLen
	)
	headerBuf := bytes.NewBuffer(nil)
	dictName := res.DictName()
	err := headerTpl.Execute(headerBuf, HeaderTemplateInput{
		Terms:     terms[:termsCount],
		Term:      html.EscapeString(termsJoined),
		DictName:  dictName,
		Score:     res.Score() >> 1,
		ShowTerms: dictmgr.DictShowTerms(dictmgr.ResultDictKey(res)),
	})
	if err != nil {
		return "", err
	}
	return headerBuf.String(), nil
}
