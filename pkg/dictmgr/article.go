package dictmgr

import (
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	std_html "html"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	common "codeberg.org/ilius/go-dict-commons"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/dictmgr/internal/dicts"
	"github.com/ilius/ayandict/v3/pkg/html"
)

var (
	srcRE  = regexp.MustCompile(` src="[^<>"]*?"`)
	srcRE2 = regexp.MustCompile(` src='[^<>']*?'`)

	emptySoundRE = regexp.MustCompile(`<a [^<>]*href="sound://[^<>"]*?"></a>`)
	hrefSoundRE  = regexp.MustCompile(` href="sound://[^<>"]*?"`)
	audioRE      = regexp.MustCompile(`<audio[ >].*?</audio>`)

	linkUnclosedRE = regexp.MustCompile(`<link [^<>]+[^/<>]>`)

	linkRE = regexp.MustCompile(`<link [^<>]+>`)

	colorRE      = regexp.MustCompile(` color=["']#?[a-zA-Z0-9]+["']`)
	styleColorRE = regexp.MustCompile(`color:#?[a-zA-Z0-9]+`)

	hrefWordLinkRE = regexp.MustCompile(
		`(?i) href="(?:bword|entry)://[^"<>]*?"| href='(?:bword|entry)://[^'<>]*?'`,
	)

	badgeLeadingSpaceRE = regexp.MustCompile(
		`(?i)(<span\b[^>]*\sclass\s*=\s*(?:"(?:[^"]*\s)?(?:usage|label)(?:\s[^"]*)?"|'(?:[^']*\s)?(?:usage|label)(?:\s[^']*)?'|(?:usage|label))[^>]*>)\s+`,
	)
)

const (
	singleQuote   = byte(39)
	webPlayImage  = "/web/audio-play.png"
	playImageName = "audio-play.png"
)

var playImagePath = filepath.Join(config.Paths.CacheDir(), playImageName)

type DictProcessor struct {
	common.Dictionary
	conf  *config.Config
	flags uint32

	playImageMutex sync.Mutex

	httpClient *http.Client
}

func NewDictProcessor(dic common.Dictionary, conf *config.Config, flags uint32) *DictProcessor {
	return &DictProcessor{
		Dictionary: dic,
		conf:       conf,
		flags:      flags,

		httpClient: &http.Client{
			Timeout: conf.ResourceHttpDownloadTimeout,
		},
	}
}

func (p *DictProcessor) dictResLocalURL(relPath string) string {
	relPath = strings.TrimLeft(relPath, "/")
	// TODO: add a config to remove "res/" prefix
	if p.flags&common.ResultFlag_Web > 0 {
		values := url.Values{}
		values.Add("dictName", p.DictName())
		values.Add("dictKey", dicts.DictKey(p.Dictionary))
		values.Add("path", relPath)
		return DictResPathBase + "?" + values.Encode()
	}
	return p.ResourceURL() + "/" + relPath
}

func (p *DictProcessor) unquoteValue(quoted string) (bool, string) {
	// FIXME: fails to unquote single-quoted string
	if quoted[0] == singleQuote {
		return true, quoted[1 : len(quoted)-1]
	}
	urlStr, err := strconv.Unquote(quoted)
	if err != nil {
		slog.Error("error in unquoting url", "err", err, "quoted", quoted)
		return false, ""
	}
	return true, urlStr
}

func sha1sumStr(s string) string {
	_hash := sha1.New()
	_hash.Write([]byte(s))
	return hex.EncodeToString(_hash.Sum(nil))
}

func (p *DictProcessor) fixResHttpURL(_url *url.URL) (bool, string) {
	if p.flags&common.ResultFlag_Web > 0 {
		return false, ""
	}
	urlStr := _url.String()
	fname := sha1sumStr(urlStr)
	// slog.Info("fixResURL: http(s)", "url", _url, "fname", fname)
	dpath := filepath.Join(config.Paths.CacheDir(), "res")
	fpath := filepath.Join(dpath, fname)
	_, err := os.Stat(fpath)
	if err == nil {
		return true, fpath
	}
	if !os.IsNotExist(err) {
		slog.Error("unexpected error in stat", "err", err)
		return false, ""
	}
	err = os.MkdirAll(dpath, 0o755)
	if err != nil {
		slog.Error("error creating directory", "err", err, "dpath", dpath)
		return false, ""
	}
	slog.Info("downloading res file", "url", urlStr, "fpath", fpath)
	resp, err := p.httpClient.Get(urlStr)
	if err != nil {
		slog.Error("error downloading res file", "err", err, "url", urlStr)
		return false, ""
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		slog.Error("error downloading res file", "err", err, "url", urlStr)
		return false, ""
	}
	err = os.WriteFile(fpath, data, 0o644)
	if err != nil {
		slog.Error("error writing res file", "err", err, "fpath", fpath, "url", urlStr)
		return false, ""
	}
	return true, fpath
}

func (p *DictProcessor) parseInlineData(s string) ([]byte, string) {
	if p.flags&common.ResultFlag_Web > 0 {
		return nil, ""
	}
	s = s[5:] // remove data:
	pos := strings.Index(s, ";")
	if pos < 0 {
		slog.Error("parseInlineData: invalid inline data: no semi-colon", "s", s)
		return nil, ""
	}
	s, mimeType := s[pos+1:], s[:pos]
	pos = strings.Index(s, ",")
	if pos < 0 {
		slog.Error("parseInlineData: invalid inline data: comma and encoding", "s", s)
		return nil, ""
	}
	s, encoding := s[pos+1:], s[:pos]
	switch encoding {
	case "base64":
		data, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			slog.Error("parseInlineData: bad base64 string", "err", err, "s", s)
			return nil, ""
		}
		return data, mimeType
	}
	return nil, ""
}

func (p *DictProcessor) extFromMimeType(mimeType string) string {
	ext := extByMimeTypeMap[mimeType]
	if ext != "" {
		return "." + ext
	}
	return ""
}

func (p *DictProcessor) fixResDataURL(s string) (bool, string) {
	data, mimeType := p.parseInlineData(s)
	if data == nil {
		return false, ""
	}
	_hash := sha1.New()
	_hash.Write(data)
	fname := hex.EncodeToString(_hash.Sum(nil)) + p.extFromMimeType(mimeType)
	dpath := filepath.Join(config.Paths.CacheDir(), "res")
	fpath := filepath.Join(dpath, fname)
	_, err := os.Stat(fpath)
	if err == nil {
		return true, fpath
	}
	if !os.IsNotExist(err) {
		slog.Error("unexpected error in stat", "err", err)
		return false, ""
	}
	err = os.MkdirAll(dpath, 0o755)
	if err != nil {
		slog.Error("error creating directory", "err", err, "dpath", dpath)
		return false, ""
	}
	err = os.WriteFile(fpath, data, 0o644)
	if err != nil {
		slog.Error("error writing res file", "err", err, "fpath", fpath)
		return false, ""
	}
	return true, fpath
}

func (p *DictProcessor) fixResURL(quoted string) (bool, string) {
	ok, urlStr := p.unquoteValue(quoted)
	if !ok {
		return false, ""
	}
	if urlStr == webPlayImage {
		return false, ""
	}
	if strings.HasPrefix(urlStr, "data:") {
		return p.fixResDataURL(urlStr)
	}
	_url, err := url.Parse(urlStr)
	if err != nil {
		slog.Error("error in parsing url", "err", err, "urlStr", urlStr)
		return false, ""
	}
	// slog.Info("fixResURL", "scheme", _url.Scheme)
	switch _url.Scheme {
	case "":
		return true, p.dictResLocalURL(_url.Path)
	case "file":
		pathStr := _url.Host
		if _url.Path != "" {
			pathStr += "/" + _url.Path
		}
		return true, p.dictResLocalURL(pathStr)
	case "http", "https":
		return p.fixResHttpURL(_url)
	default:
		slog.Warn("fixResURL: unknown schema", "scheme", _url.Scheme)
	}
	return false, ""
}

func (p *DictProcessor) fixSoundURL(quoted string) (bool, string) {
	ok, urlStr := p.unquoteValue(quoted)
	if !ok {
		return false, ""
	}
	return true, p.dictResLocalURL(urlStr[len("sound://"):])
}

func (*DictProcessor) fixEmptySoundLink(defi string, playImg string) string {
	subFunc := func(match string) string {
		return match[:len(match)-4] + playImg + "</a>"
	}
	return emptySoundRE.ReplaceAllStringFunc(defi, subFunc)
}

func (p *DictProcessor) fixHrefSound(defi string) string {
	subFunc := func(match string) string {
		// slog.Info("hrefSoundSub: match:", match)
		ok, _url := p.fixSoundURL(match[6:])
		if !ok {
			return match
		}
		newStr := " href=" + strconv.Quote(_url)
		// slog.Info("hrefSoundSub:", newStr)
		return newStr
	}
	return hrefSoundRE.ReplaceAllStringFunc(defi, subFunc)
}

func (*DictProcessor) findParsedTags(node *html.Node, tagName string) []*html.Node {
	result := []*html.Node{}

	var recurse func(argNode *html.Node)

	recurse = func(argNode *html.Node) {
		if argNode.Data == tagName {
			result = append(result, argNode)
			return
		}
		child := argNode.FirstChild
		for child != nil {
			recurse(child)
			child = child.NextSibling
		}
	}

	recurse(node)
	return result
}

func (*DictProcessor) getAttr(node *html.Node, attrName string) string {
	for _, attr := range node.Attr {
		if attr.Key == attrName {
			return attr.Val
		}
	}
	return ""
}

func (p *DictProcessor) fixAudioTag(
	defi string,
	playImage string,
) string {
	// fix <audio ...><source src="..."></audio>
	// value for src= is already fixed
	// just need to replace `<source ...>` with `<a ...>Audio</a>`
	// and remove <audio ...> and </audio>
	// but I decided to use an html parsing library
	// I only found golang.org/x/net/html
	// which always starts from <html><body>...
	// so I had to resursivly find all <source> tags
	// and the extract src attributes
	// there might be multiple <source> tags, with mp3, ogg etc
	// but QMediaPlayer does not play ogg for me
	subFunc := func(match string) string {
		root, err := html.Parse(bytes.NewBufferString(match))
		if err != nil {
			return match
		}
		parts := []string{}
		for _, sourceNode := range p.findParsedTags(root, "source") {
			src := p.getAttr(sourceNode, "src")
			if src == "" {
				continue
			}
			parts = append(parts, "<a href="+
				strconv.Quote(std_html.EscapeString(src))+
				">"+playImage+"</a>")
		}
		return strings.Join(parts, ", ")
	}
	defi = audioRE.ReplaceAllStringFunc(defi, subFunc)
	return defi
}

func (p *DictProcessor) fixFileSrc(defi string) string {
	srcSub := func(match string) string {
		ok, urlStr := p.fixResURL(match[5:])
		if !ok {
			return match
		}
		newStr := " src=" + strconv.Quote(urlStr)
		return newStr
	}
	defi = srcRE.ReplaceAllStringFunc(defi, srcSub)
	return srcRE2.ReplaceAllStringFunc(defi, srcSub)
}

// hrefWordLinkSub fixes several problems, working around qt bugs
// on handling links
// problem 1: href value has space
// for example: <a href="bword://abscisic acid">
// clicking on these link do not work
// .OnAnchorClicked will get an empty url
// link.ToString(qt.QUrl__None) == ""
// unless I remove the word-link scheme prefix
// also tried replacing space with %20
// problem 2: href value has quoted unicode characters, using &#...;
// like "fl&#x205;k" for "flȅk", when you click on link, qt redirects to
// a non-sense term, and does not even emit AnchorClicked signal
//
// The scheme is removed and the target is percent-decoded, so qt sees a plain
// relative href (whose path it decodes correctly) instead of a host.
func (p *DictProcessor) hrefWordLinkSub(match string) string {
	const prefix = ` href=`
	rest := match[len(prefix):]
	if len(rest) < 2 {
		return match
	}
	quote := rest[:1]
	value := rest[1:]
	if strings.HasSuffix(value, quote) {
		value = value[:len(value)-1]
	}
	term, ok := WordLinkTerm(html.UnescapeString(value))
	if !ok {
		return match
	}
	return prefix + quote + std_html.EscapeString(term) + quote
}

func (p *DictProcessor) embedExternalStyle(defi string) string {
	resDir := p.ResourceDir()

	subFunc := func(match string) string {
		_, q_href, ok := strings.Cut(match, ` href=`)
		if !ok {
			return match
		}
		j := strings.Index(q_href[1:], q_href[:1])
		if j < 0 {
			slog.Error("linkSub: did not find quote end in q_href", "q_href", q_href)
			return match
		}
		href := q_href[1 : j+1]
		if strings.Contains(href, "://") {
			// TODO: download?
			return match
		}
		data, err := os.ReadFile(filepath.Join(resDir, href))
		if err != nil {
			if os.IsNotExist(err) {
				slog.Warn("external style file not found", "err", err)
			} else {
				slog.Error("error loading external style file", "err", err)
			}
			return match
		}
		return fmt.Sprintf("<style>\n%s\n</style>", string(data))
	}

	defi = linkRE.ReplaceAllStringFunc(defi, subFunc)
	return defi
}

func (p *DictProcessor) applyColorMapping(defi string) string {
	colorMapping := p.conf.ColorMapping
	if len(colorMapping) == 0 {
		return defi
	}
	colorSub := func(match string) string {
		key := match[len(` color="`) : len(match)-1]
		if key == "" {
			return match
		}
		if key[0] == '#' {
			key = key[1:]
		}
		color, ok := colorMapping[key]
		if !ok || color == "" {
			return match
		}
		return match[:len(` color="`)] + color + match[len(match)-1:]
	}
	styleColorSub := func(match string) string {
		key := match[len("color:"):]
		if key == "" {
			return match
		}
		if key[0] == '#' {
			key = key[1:]
		}
		color, ok := colorMapping[key]
		if !ok || color == "" {
			return match
		}
		return "color:" + color
	}

	defi = colorRE.ReplaceAllStringFunc(defi, colorSub)
	defi = styleColorRE.ReplaceAllStringFunc(defi, styleColorSub)
	return defi
}

func (p *DictProcessor) createPlayImage() bool {
	_, statErr := os.Stat(playImagePath)
	if statErr == nil {
		return true
	}

	p.playImageMutex.Lock()
	defer p.playImageMutex.Unlock()

	data, err := res.ReadFile("res/" + playImageName)
	if err != nil {
		slog.Error("error reading play image file from memory: " + err.Error())
		return false
	}
	err = os.WriteFile(playImagePath, data, 0o644)
	if err != nil {
		slog.Error("error writing play image file: "+err.Error(), "playImagePath", playImagePath)
		return false
	}
	return true
}

func (p *DictProcessor) getPlayImage() string {
	if p.flags&common.ResultFlag_Web > 0 {
		return fmt.Sprintf(
			`<img src="%s" />`, webPlayImage,
		)
	}
	if !p.createPlayImage() {
		return ""
	}

	_url := url.URL{}
	_url.Scheme = "file"
	_url.Path = playImagePath
	_urlStr := _url.String()
	return fmt.Sprintf(
		`<img src=%s />`,
		strconv.Quote(_urlStr),
	)
}

func (p *DictProcessor) FixDefiHTML(defi string) string {
	conf := p.conf
	flags := p.flags
	var playImage string
	hasResource := p.ResourceDir() != ""
	_fixAudio := conf.Audio && flags&common.ResultFlag_FixAudio > 0
	if _fixAudio {
		playImage = p.getPlayImage()
		defi = p.fixEmptySoundLink(defi, playImage)
		if hasResource {
			defi = p.fixHrefSound(defi)
		}
	}
	if hasResource && flags&common.ResultFlag_FixFileSrc > 0 {
		defi = p.fixFileSrc(defi)
	}
	if _fixAudio {
		defi = p.fixAudioTag(defi, playImage)
	}
	if flags&common.ResultFlag_QTextBrowser > 0 {
		if strings.Contains(defi, "<link ") && !strings.Contains(defi, "</link>") {
			defi = linkUnclosedRE.ReplaceAllStringFunc(
				defi,
				func(match string) string {
					return match[:len(match)-1] + "/>"
				},
			)
		}
	}
	if conf.EmbedExternalStylesheet {
		defi = p.embedExternalStyle(defi)
	}
	if flags&common.ResultFlag_FixWordLink > 0 {
		defi = hrefWordLinkRE.ReplaceAllStringFunc(defi, p.hrefWordLinkSub)
	}
	if flags&common.ResultFlag_ColorMapping > 0 {
		defi = p.applyColorMapping(defi)
	}
	defi = badgeLeadingSpaceRE.ReplaceAllString(defi, "${1}&nbsp;")
	return defi
}
