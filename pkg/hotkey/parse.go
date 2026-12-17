package hotkey

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	ModAlt   uint32 = 0x0001
	ModCtrl  uint32 = 0x0002
	ModShift uint32 = 0x0004
	ModWin   uint32 = 0x0008
)

const (
	VKSpace        uint32 = 0x20
	VKTab          uint32 = 0x09
	VKBackspace    uint32 = 0x08
	VKEnter        uint32 = 0x0D
	VKEscape       uint32 = 0x1B
	VKInsert       uint32 = 0x2D
	VKDelete       uint32 = 0x2E
	VKHome         uint32 = 0x24
	VKEnd          uint32 = 0x23
	VKPageUp       uint32 = 0x21
	VKPageDown     uint32 = 0x22
	VKUp           uint32 = 0x26
	VKDown         uint32 = 0x28
	VKLeft         uint32 = 0x25
	VKRight        uint32 = 0x27
	VKPrint        uint32 = 0x2C
	VKPause        uint32 = 0x13
	VKClear        uint32 = 0x0C
	VKMinus        uint32 = 0xBD
	VKEqual        uint32 = 0xBB
	VKPlus         uint32 = 0xBB
	VKComma        uint32 = 0xBC
	VKPeriod       uint32 = 0xBE
	VKSlash        uint32 = 0xBF
	VKSemicolon    uint32 = 0xBA
	VKBackslash    uint32 = 0xDC
	VKLeftBracket  uint32 = 0xDB
	VKRightBracket uint32 = 0xDD
	VKQuote        uint32 = 0xDE
	VKBackquote    uint32 = 0xC0
)

type Chord struct {
	Mods uint32
	VK   uint32
}

var keyByName = map[string]uint32{
	"SPACE":        VKSpace,
	"TAB":          VKTab,
	"BACKSPACE":    VKBackspace,
	"BACK":         VKBackspace,
	"ENTER":        VKEnter,
	"RETURN":       VKEnter,
	"ESC":          VKEscape,
	"ESCAPE":       VKEscape,
	"INSERT":       VKInsert,
	"INS":          VKInsert,
	"DELETE":       VKDelete,
	"DEL":          VKDelete,
	"HOME":         VKHome,
	"END":          VKEnd,
	"PAGEUP":       VKPageUp,
	"PGUP":         VKPageUp,
	"PAGEDOWN":     VKPageDown,
	"PGDN":         VKPageDown,
	"UP":           VKUp,
	"DOWN":         VKDown,
	"LEFT":         VKLeft,
	"RIGHT":        VKRight,
	"PRINT":        VKPrint,
	"PRINTSCREEN":  VKPrint,
	"PAUSE":        VKPause,
	"CLEAR":        VKClear,
	"MINUS":        VKMinus,
	"-":            VKMinus,
	"EQUAL":        VKEqual,
	"=":            VKEqual,
	"PLUS":         VKPlus,
	"+":            VKPlus,
	"COMMA":        VKComma,
	",":            VKComma,
	"PERIOD":       VKPeriod,
	"DOT":          VKPeriod,
	".":            VKPeriod,
	"SLASH":        VKSlash,
	"/":            VKSlash,
	"SEMICOLON":    VKSemicolon,
	";":            VKSemicolon,
	"BACKSLASH":    VKBackslash,
	`\`:            VKBackslash,
	"LEFTBRACKET":  VKLeftBracket,
	"[":            VKLeftBracket,
	"RIGHTBRACKET": VKRightBracket,
	"]":            VKRightBracket,
	"QUOTE":        VKQuote,
	`'`:            VKQuote,
	"BACKQUOTE":    VKBackquote,
	"TILDE":        VKBackquote,
	"`":            VKBackquote,
}

func splitChordParts(s string) []string {
	parts := strings.Split(s, "+")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	n := len(parts)
	if n >= 2 && parts[n-1] == "" && parts[n-2] == "" {
		parts = append(parts[:n-2], "+")
	}
	return parts
}

func splitSequence(s string) []string {
	if s == "," {
		return []string{s}
	}
	var parts []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] != ',' {
			continue
		}
		j := i - 1
		for j >= start && (s[j] == ' ' || s[j] == '\t') {
			j--
		}
		if j >= start && s[j] == '+' {
			continue
		}
		parts = append(parts, s[start:i])
		start = i + 1
	}
	parts = append(parts, s[start:])
	return parts
}

func ParseChord(s string) (Chord, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Chord{}, fmt.Errorf("empty hotkey chord")
	}
	var c Chord
	for _, rawPart := range splitChordParts(s) {
		part := strings.ToUpper(strings.TrimSpace(rawPart))
		if part == "" {
			return Chord{}, fmt.Errorf("invalid hotkey chord %q", s)
		}
		switch part {
		case "CTRL", "CONTROL":
			c.Mods |= ModCtrl
			continue
		case "ALT":
			c.Mods |= ModAlt
			continue
		case "SHIFT":
			c.Mods |= ModShift
			continue
		case "WIN", "WINDOWS", "META", "SUPER":
			c.Mods |= ModWin
			continue
		}
		if c.VK != 0 {
			return Chord{}, fmt.Errorf("multiple keys in hotkey chord %q", s)
		}
		vk, ok := parseKey(part)
		if !ok {
			return Chord{}, fmt.Errorf("unknown key %q in hotkey chord %q", rawPart, s)
		}
		c.VK = vk
	}
	if c.VK == 0 {
		return Chord{}, fmt.Errorf("missing key in hotkey chord %q", s)
	}
	return c, nil
}

func parseKey(part string) (uint32, bool) {
	if vk, ok := keyByName[part]; ok {
		return vk, true
	}
	if len(part) == 1 {
		ch := part[0]
		if (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
			return uint32(ch), true
		}
	}
	if strings.HasPrefix(part, "F") {
		n, err := strconv.Atoi(part[1:])
		if err == nil && n >= 1 && n <= 24 {
			return uint32(0x70 + n - 1), true
		}
	}
	return 0, false
}

func Parse(s string) ([]Chord, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	parts := splitSequence(s)
	if len(parts) > 2 {
		return nil, fmt.Errorf("hotkey sequence supports at most 2 chords: %q", s)
	}
	seq := make([]Chord, 0, len(parts))
	for _, part := range parts {
		c, err := ParseChord(part)
		if err != nil {
			return nil, err
		}
		seq = append(seq, c)
	}
	return seq, nil
}
