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

func TestBadgeLeadingSpaces(t *testing.T) {
	conf := config.Default()
	low := &common.SearchResultLow{
		F_Terms: []string{"w"},
		Items: func() []*common.SearchResultItem {
			return []*common.SearchResultItem{
				{
					Type: 'x',
					Data: []byte(`<k>w</k><dtrn><c class="usage" c="green"> مهجور </c></dtrn>`),
				},
				{
					Type: 'h',
					Data: []byte(`<span class="label" style="background:red;"> foo </span>`),
				},
			}
		},
	}
	res := NewSearchResult(low, fakeDict{}, conf, 0)
	defs := res.DefinitionsHTML()
	if len(defs) != 2 {
		t.Fatalf("got %d definitions", len(defs))
	}
	wantXDXF := `<div class="article"><div class="k"><b>w</b></div>` +
		`<span class="usage" style="color:white;background:green;` +
		`padding-left:3px;padding-right:3px;border-radius:0.5ex;">` +
		`&nbsp;مهجور </span></div><br/>` + "\n"
	if defs[0] != wantXDXF {
		t.Errorf("got:\n%s\nwant:\n%s", defs[0], wantXDXF)
	}
	wantHTML := `<span class="label" style="background:red;">&nbsp;foo </span><br/>` + "\n"
	if defs[1] != wantHTML {
		t.Errorf("got:\n%s\nwant:\n%s", defs[1], wantHTML)
	}
}
