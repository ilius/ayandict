package dictmgr

import (
	"testing"

	common "codeberg.org/ilius/go-dict-commons"
	"github.com/ilius/ayandict/v3/pkg/config"
)

type fakeDict struct {
	common.Dictionary
}

func (fakeDict) DictName() string {
	return "test"
}

func (fakeDict) ResourceDir() string {
	return ""
}

func TestXDXFDefinition(t *testing.T) {
	conf := config.Default()
	conf.XDXFPronColor = "blue"
	low := &common.SearchResultLow{
		F_Terms: []string{"w"},
		Items: func() []*common.SearchResultItem {
			return []*common.SearchResultItem{
				{
					Type: 'x',
					Data: []byte(`<k>w</k><tr>t</tr>` + "\x00"),
				},
			}
		},
	}
	res := NewSearchResult(
		low, // res
		fakeDict{},
		conf,
		0, // flags
	)
	defs := res.DefinitionsHTML()
	if len(defs) != 1 {
		t.Fatalf("got %d definitions", len(defs))
	}
	want := `<div class="article"><div class="k"><b>w</b></div>` +
		`/<font color="blue">t</font>/<br/></div><br/>` + "\n"
	if defs[0] != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			defs[0],               // args
			want,                  // args
		)
	}
}
