package xdxf

import "testing"

type sample struct {
	name     string
	inner    string
	expected string
}

var samples = []sample{
	{
		name: "issue562",
		inner: "<k>grzebiący</k><def> <def> <pos>прич. от</pos> <b>grzebać</b>; " +
			"</def><def><co> grzebiące, grzebiących</co> <pos>мн. зоол.</pos> " +
			"кури́ные <pos>lm</pos> (Galliformes) </def></def>",
		expected: `<div class="article"><div class="k"><b>grzebiący</b></div>` +
			`<ul><li><span class="pos"><font color="green"><i>прич. от</i>` +
			`</font></span> <b>grzebać</b>; </li>` +
			`<li><span class="co">(grzebiące, grzebiących)</span> ` +
			`<span class="pos"><font color="green"><i>мн. зоол.</i>` +
			`</font></span> кури́ные <span class="pos">` +
			`<font color="green"><i>lm</i></font></span>` +
			` (Galliformes) </li></ul></div>`,
	},
	{
		name: "kref_spaces",
		inner: "<k>cross-reference</k>\n<dtrn>see <kref>other</kref> here and " +
			`<kref k="target word">target</kref></dtrn>`,
		expected: `<div class="article"><div class="k"><b>cross-reference</b></div>` +
			`see <a class="kref" href="entry://other">other</a> here and ` +
			`<a class="kref" href="entry://target%20word">target</a></div>`,
	},
	{
		name:     "newlines",
		inner:    "<k>newlines</k>\n<abr>noun</abr>\n<dtrn>line one\nline two\n\nline four</dtrn>",
		expected: `<div class="article"><div class="k"><b>newlines</b></div>` + `<span class="abr"><font color="green"><i>noun</i></font></span>` + `<br/>line one<br/>line two<br/>line four</div>`,
	},
	{
		name: "lingvo_entry",
		inner: "<k>abstinence</k>\n<tr>ˈæbstɪnən(t)s</tr> \n <abr>сущ.</abr>\n" +
			" 1) <c><dtrn><co>= abstention</co></dtrn></c>\n" +
			"  а) <dtrn>воздержание; умеренность</dtrn>\n" +
			"   <ex>abstinence from meat — вегетарианство</ex>\n" +
			" 2) <dtrn><abr>рел.</abr> соблюдение поста, пост</dtrn>\n" +
			"  <ex>day of abstinence — постный день</ex>",
		expected: `<div class="article"><div class="k"><b>abstinence</b></div>` +
			`/<font color="gray">ˈæbstɪnən(t)s</font>/<br/>` +
			`<span class="abr"><font color="green">` +
			`<i>сущ.</i></font></span><br/> 1) ` +
			`<font color="green"><span class="co">(= abstention)</span></font>` +
			`<br/>  а) воздержание; умеренность<br/>   ` +
			`<div class="example" style="padding: 10px 0px;">` +
			`abstinence from meat — вегетарианство</div>` +
			`2) ` +
			`<span class="abr"><font color="green"><i>рел.</i></font></span> ` +
			`соблюдение поста, пост<br/>  ` +
			`<div class="example" style="padding: 10px 0px;">` +
			`day of abstinence — постный день</div></div>`,
	},
	{
		name: "ex_orig_tran",
		inner: "<k>example</k>\n<dtrn>definition text</dtrn>\n" +
			"<ex>Пример <ex_orig>original</ex_orig> <ex_tran>translation</ex_tran></ex>",
		expected: `<div class="article"><div class="k"><b>example</b></div>` +
			`definition text<br/>` +
			`<div class="example" style="padding: 10px 0px;">` +
			`Пример <i>original</i> <i>translation</i></div></div>`,
	},
	{
		name: "ex_transl",
		inner: "<k>example</k>\n<ex>Пример <ex_orig>original</ex_orig> " +
			"<ex_transl>translation</ex_transl></ex>",
		expected: `<div class="article"><div class="k"><b>example</b></div>` +
			`<div class="example" style="padding: 10px 0px;">` +
			`Пример <i>original</i> <i>translation</i></div></div>`,
	},
	{
		name: "inline_format_extra",
		inner: "<k>mark</k>\n<dtrn><mrkd>marked</mrkd> <big>big</big> " +
			"<small>small</small> text</dtrn>",
		expected: `<div class="article"><div class="k"><b>mark</b></div>` +
			`<span class="mrkd"><b>marked</b></span> <big>big</big> ` +
			`<small>small</small> text</div>`,
	},
	{
		name: "sr_categ_span",
		inner: "<k>cat</k>\n<sr>sense region</sr>\n" +
			"<dtrn><categ>category</categ> <span>span text</span></dtrn>",
		expected: `<div class="article"><div class="k"><b>cat</b></div>` +
			`<div class="sr">sense region</div>` +
			`<span style="background-color: green;">category</span> ` +
			`<span>span text</span></div>`,
	},
	{
		name:     "rref",
		inner:    "<k>r</k>\n<dtrn>see <rref>reference</rref></dtrn>",
		expected: `<div class="article"><div class="k"><b>r</b></div>see reference</div>`,
	},
	{
		name:     "deftext",
		inner:    "<k>d</k><def><deftext>term</deftext><def>meaning</def></def>",
		expected: `<div class="article"><div class="k"><b>d</b></div>` + `<div>term<div>meaning</div></div></div>`,
	},
	{
		name:     "def_under_ex",
		inner:    "<k>x</k><ex><def>inside example</def></ex>",
		expected: `<div class="article"><div class="k"><b>x</b></div>` + `<div class="example" style="padding: 10px 0px;">` + `<li>inside example</li></div></div>`,
	},
	{
		name:  "deftext_under_ex",
		inner: "<k>x</k><ex><def><deftext>term</deftext><def>meaning</def></def></ex>",
		expected: `<div class="article"><div class="k"><b>x</b></div>` +
			`<div class="example" style="padding: 10px 0px;">` +
			`<li>term<div>meaning</div></li></div></div>`,
	},
	{
		name:  "nested_defs_under_other",
		inner: "<k>x</k><blockquote><def><def>a</def><def>b</def></def></blockquote>",
		expected: `<div class="article"><div class="k"><b>x</b></div>` +
			`<div class="m"><li><ul><li>a</li><li>b</li></ul></li></div></div>`,
	},
	{
		name:  "img_lang",
		inner: `<k>i</k><dtrn><img src="a.png" xml:lang="fa"/></dtrn>`,
		expected: `<div class="article"><div class="k"><b>i</b></div>` +
			`<img src="a.png" lang="fa" dir="rtl"/></div>`,
	},
	{
		name:     "kref_no_text",
		inner:    "<k>k</k><dtrn><kref></kref></dtrn>",
		expected: `<div class="article"><div class="k"><b>k</b></div>` + `<a class="kref" href="entry://"></a></div>`,
	},
	{
		name:     "nested_defs",
		inner:    "<k>polysemy</k><def><def>first meaning</def><def>second meaning</def></def>",
		expected: `<div class="article"><div class="k"><b>polysemy</b></div>` + `<ul><li>first meaning</li><li>second meaning</li></ul></div>`,
	},
	{
		name:     "nested_defs_three",
		inner:    "<k>polysemy</k><def><def>first</def><def>second</def><def>third</def></def>",
		expected: `<div class="article"><div class="k"><b>polysemy</b></div>` + `<ol><li>first</li><li>second</li><li>third</li></ol></div>`,
	},
	{
		name:     "nested_defs_deep",
		inner:    "<k>deep</k><def><def><def>a</def><def>b</def></def><def>c</def></def>",
		expected: `<div class="article"><div class="k"><b>deep</b></div>` + `<ul><li><ul><li>a</li><li>b</li></ul></li><li>c</li></ul></div>`,
	},
	{
		name:     "single_def",
		inner:    "<k>single</k><def>one meaning only</def>",
		expected: `<div class="article"><div class="k"><b>single</b></div>` + `<div>one meaning only</div></div>`,
	},
	{
		name: "transcription",
		inner: "<k>'Arry</k>\n<tr>ˈærɪ</tr>\n <abr>сущ.</abr>\n " +
			"1) <c><dtrn><co><abr><i>прост.</i></abr>; = <kref>Harry</kref></co></dtrn></c>",
		expected: `<div class="article"><div class="k"><b>'Arry</b></div>` +
			`/<font color="gray">ˈærɪ</font>/<br/>` +
			`<span class="abr"><font color="green"><i>сущ.</i>` +
			`</font></span><br/> 1) ` +
			`<font color="green"><span class="co">(<span class="abr">` +
			`<font color="green"><i><i>прост.</i></i></font></span>; = ` +
			`<a class="kref" href="entry://Harry">Harry</a>)</span></font></div>`,
	},
	{
		name: "image_ex",
		inner: `<k>image</k>` + "\n" + `<dtrn>see <img src="pic.png" alt="pic"/></dtrn>` + "\n" +
			`<ex>with an <img src="ex.png"/></ex>`,
		expected: `<div class="article"><div class="k"><b>image</b></div>` +
			`see <img src="pic.png" alt="pic"/><br/>` +
			`<div class="example" style="padding: 10px 0px;">` +
			`with an <img src="ex.png"/></div></div>`,
	},
	{
		name: "iref",
		inner: `<k>link</k>` + "\n" + `<dtrn>see <iref href="http://example.com">external</iref> ` +
			`and <iref href="sound.mp3">audio</iref></dtrn>`,
		expected: `<div class="article"><div class="k"><b>link</b></div>` +
			`see <a class="iref" href="http://example.com">external</a> and ` +
			`<a class="iref" href="sound.mp3">🔊</a></div>`,
	},
	{
		name:  "nu_opt",
		inner: "<k>Glamorgan<nu /><opt>shire</opt><nu /></k>\n<dtrn>a county in Wales</dtrn>",
		expected: `<div class="article"><div class="k"><b>Glamorgan (shire)</b></div>` +
			`a county in Wales</div>`,
	},
	{
		name:  "blockquote",
		inner: "<k>quote</k>\n<dtrn>definition</dtrn>\n<blockquote>quoted passage</blockquote>",
		expected: `<div class="article"><div class="k"><b>quote</b></div>` +
			`definition<br/><div class="m">quoted passage</div></div>`,
	},
	{
		name:  "gr_c",
		inner: `<k>grammar</k>` + "\n" + `<dtrn>word <c c="blue">colored</c> <gr>gram.</gr> ` + `and <c>default green</c> text</dtrn>`,
		expected: `<div class="article"><div class="k"><b>grammar</b></div>` +
			`word <font color="blue">colored</font> ` +
			`<font color="green">gram.</font> ` +
			`and <font color="green">default green</font> text</div>`,
	},
	{
		name: "freedict_badges",
		inner: `<k>tags</k>` + "\n" + `<dtrn><c class="usage" c="green">[informal]</c> ` +
			`<c class="label" c="darkblue">[abbr]</c> text</dtrn>`,
		expected: `<div class="article"><div class="k"><b>tags</b></div>` +
			`<span class="usage" style="color:white;background:green;` +
			`padding-left:3px;padding-right:3px;border-radius:0.5ex;">` +
			`[informal]</span> ` +
			`<span class="label" style="color:white;background:darkblue;` +
			`padding-left:3px;padding-right:3px;border-radius:0.5ex;">` +
			`[abbr]</span> text</div>`,
	},
	{
		name:  "badge_spaces",
		inner: `<k>tags</k>` + "\n" + `<dtrn><c class="usage" c="green"> obsolete </c> text</dtrn>`,
		expected: `<div class="article"><div class="k"><b>tags</b></div>` +
			`<span class="usage" style="color:white;background:green;` +
			`padding-left:3px;padding-right:3px;border-radius:0.5ex;">` +
			` obsolete </span> text</div>`,
	},
	{
		name: "basic_format",
		inner: "<k>format</k>\n<dtrn>normal <b>bold</b> <i>italic</i> <u>under</u> " +
			"<sub>sub</sub> <sup>sup</sup> <tt>mono</tt> text</dtrn>",
		expected: `<div class="article"><div class="k"><b>format</b></div>` +
			`normal <b>bold</b> <i>italic</i> <u>under</u> ` +
			`<sub>sub</sub> <sup>sup</sup> <tt>mono</tt> text</div>`,
	},
	{
		name:  "etm_abbr",
		inner: "<k>etymology</k>\n<dtrn>from <etm>Latin word</etm>, <abbr>abbr.</abbr></dtrn>",
		expected: `<div class="article"><div class="k"><b>etymology</b></div>` +
			`from Latin word, <i>abbr.</i></div>`,
	},
	{
		name:     "br_inline",
		inner:    "<k>br</k>\n<dtrn>first<br/>second <br/> third</dtrn>",
		expected: `<div class="article"><div class="k"><b>br</b></div>` + `first<br/>second <br/>third</div>`,
	},
	{
		name: "kref_list_trailing_newline",
		inner: "<k>w</k><def><def><div class=\"trans\">\n\t" +
			"<kref k=\"a\">a</kref>\n</div></def><def><div class=\"trans\">\n\t" +
			"<kref k=\"b\">b</kref>\n</div></def></def>",
		expected: `<div class="article"><div class="k"><b>w</b></div>` +
			`<ul><li><div><a class="kref" href="entry://a">a</a></div></li>` +
			`<li><div><a class="kref" href="entry://b">b</a></div></li></ul></div>`,
	},
	{
		name:  "gr_no_extra_break",
		inner: "<k>w</k><div dir=\"rtl\"><gr>noun</gr><br/><div class=\"trans\">text</div></div>",
		expected: `<div class="article"><div class="k"><b>w</b></div>` +
			`<div dir="rtl"><font color="green">noun</font><br/>` +
			`<div>text</div></div></div>`,
	},
}

func TestSamples(t *testing.T) {
	for _, tc := range samples {
		t.Run(tc.name, func(t *testing.T) {
			tr := NewTransformer(DefaultConfig())
			got := tr.TransformByInnerString(tc.inner)
			if got != tc.expected {
				t.Errorf(
					"got:\n%s\nwant:\n%s", // format
					got,                   // args
					tc.expected,           // args
				)
			}
		})
	}
}

func TestWhitespace(t *testing.T) {
	tr := NewTransformer(DefaultConfig())
	got := tr.TransformByInnerString(
		"<k>w</k>\n <abr>noun</abr>\n <dtrn>def <abr>m</abr> text</dtrn>",
	)
	want := `<div class="article"><div class="k"><b>w</b></div>` +
		`<span class="abr"><font color="green"><i>noun</i></font></span>` +
		`<br/> def <span class="abr"><font color="green"><i>m</i>` +
		`</font></span> text</div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}

	got = tr.TransformByInnerString(
		"<k>ADSL</k>\n See: <dtrn><kref>asymmetrical digital subscriber line</kref></dtrn>",
	)
	want = `<div class="article"><div class="k"><b>ADSL</b></div>` +
		`See: <a class="kref" href="entry://asymmetrical%20digital%20subscriber%20line">` +
		`asymmetrical digital subscriber line</a></div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}
}

func TestConfigOptions(t *testing.T) {
	conf := DefaultConfig()
	conf.ExamplePadding = 25
	got := NewTransformer(conf).TransformByInnerString("<k>x</k><ex>example</ex>")
	want := `<div class="article"><div class="k"><b>x</b></div>` +
		`<div class="example" style="padding: 25px 0px;">example</div></div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}

	conf = DefaultConfig()
	conf.PronColor = "blue"
	got = NewTransformer(conf).TransformByInnerString("<k>x</k><tr>wɜːd</tr>")
	want = `<div class="article"><div class="k"><b>x</b></div>` +
		`/<font color="blue">wɜːd</font>/<br/></div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}

	conf = DefaultConfig()
	conf.PronColor = ""
	got = NewTransformer(conf).TransformByInnerString("<k>x</k><tr>wɜːd</tr>")
	want = `<div class="article"><div class="k"><b>x</b></div>/wɜːd/<br/></div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}

	conf = DefaultConfig()
	conf.GramColor = "red"
	got = NewTransformer(conf).TransformByInnerString("<k>x</k><pos>noun</pos><c>text</c>")
	want = `<div class="article"><div class="k"><b>x</b></div>` +
		`<span class="pos"><font color="red"><i>noun</i></font></span>` +
		`<font color="red">text</font></div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}

	conf = DefaultConfig()
	conf.UsageColor = "orange"
	conf.LabelColor = "purple"
	got = NewTransformer(conf).TransformByInnerString(
		`<k>x</k><c class="usage" c="green">[informal]</c> <c class="label" c="darkblue">[abbr]</c>`,
	)
	want = `<div class="article"><div class="k"><b>x</b></div>` +
		`<span class="usage" style="color:white;background:orange;` +
		`padding-left:3px;padding-right:3px;border-radius:0.5ex;">` +
		`[informal]</span> ` +
		`<span class="label" style="color:white;background:purple;` +
		`padding-left:3px;padding-right:3px;border-radius:0.5ex;">` +
		`[abbr]</span></div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}

	conf = DefaultConfig()
	conf.UsageColor = ""
	conf.LabelColor = ""
	got = NewTransformer(conf).TransformByInnerString(
		`<k>x</k><c class="usage" c="red">[informal]</c> <c class="label">[abbr]</c>`,
	)
	want = `<div class="article"><div class="k"><b>x</b></div>` +
		`<span class="usage" style="color:white;background:red;` +
		`padding-left:3px;padding-right:3px;border-radius:0.5ex;">` +
		`[informal]</span> ` +
		`<span class="label" style="color:white;background:transparent;` +
		`padding-left:3px;padding-right:3px;border-radius:0.5ex;">` +
		`[abbr]</span></div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}
}

func TestAutoRTL(t *testing.T) {
	tr := NewTransformer(DefaultConfig())
	got := tr.TransformByInnerString(`<k>x</k><def xml:lang="fa">سلام</def>`)
	want := `<div class="article"><div class="k"><b>x</b></div>` +
		`<div lang="fa" dir="rtl">سلام</div></div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}

	for _, tc := range []struct {
		lang string
		dir  string
	}{
		{"fa", "rtl"},
		{"fa-IR", "rtl"},
		{"en", "ltr"},
		{"en-US", "ltr"},
	} {
		got := NewTransformer(DefaultConfig()).TransformByInnerString(
			`<k>x</k><def xml:lang="` + tc.lang + `">text</def>`,
		)
		if !contains(got, ` lang="`+tc.lang+`" dir="`+tc.dir+`"`) {
			t.Errorf(
				"lang %q: got %s", // format
				tc.lang,           // args
				got,               // args
			)
		}
	}

	conf := DefaultConfig()
	conf.AutoRTL = false
	got = NewTransformer(conf).TransformByInnerString(`<k>x</k><def xml:lang="fa">سلام</def>`)
	want = `<div class="article"><div class="k"><b>x</b></div>` +
		`<div lang="fa">سلام</div></div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}

	got = tr.TransformByInnerString(
		`<k>x</k><def xml:lang="fa"><def xml:lang="fa">a</def><def xml:lang="en">b</def></def>`,
	)
	want = `<div class="article"><div class="k"><b>x</b></div>` +
		`<ul lang="fa" dir="rtl"><li lang="fa" dir="rtl">a</li>` +
		`<li lang="en" dir="ltr">b</li></ul></div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}

	got = tr.TransformByInnerString(`<k>x</k><def><div dir="rtl">سلام</div></def>`)
	want = `<div class="article"><div class="k"><b>x</b></div>` +
		`<div><div dir="rtl">سلام</div></div></div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}

	got = tr.TransformByInnerString(`<k>x</k><def><div lang="fa">سلام</div></def>`)
	want = `<div class="article"><div class="k"><b>x</b></div>` +
		`<div><div lang="fa" dir="rtl">سلام</div></div></div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}

	got = tr.TransformByInnerString(`<k>x</k><def><div xml:lang="en" dir="rtl">a</div></def>`)
	want = `<div class="article"><div class="k"><b>x</b></div>` +
		`<div><div lang="en" dir="rtl">a</div></div></div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}

	got = tr.TransformByInnerString(
		`<k>x</k><def><div dir="rtl"><def><def>a</def><def>b</def></def></div></def>`,
	)
	want = `<div class="article"><div class="k"><b>x</b></div>` +
		`<div><div dir="rtl"><ul><li>a</li><li>b</li></ul></div></div></div>`
	if got != want {
		t.Errorf(
			"got:\n%s\nwant:\n%s", // format
			got,                   // args
			want,                  // args
		)
	}
}

func TestBadInner(t *testing.T) {
	tr := NewTransformer(DefaultConfig())
	inner := "<k>broken</k"
	if got := tr.TransformByInnerString(inner); got != inner {
		t.Errorf(
			"got %q, want %q", // format
			got,               // args
			inner,             // args
		)
	}
}

func contains(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
