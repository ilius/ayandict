package hotkey

import (
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		input string
		want  []Chord
	}{
		{
			input: "",
			want:  nil,
		},
		{
			input: "Ctrl+C,Ctrl+C",
			want: []Chord{
				{Mods: ModCtrl, VK: 'C'},
				{Mods: ModCtrl, VK: 'C'},
			},
		},
		{
			input: "Ctrl+Alt+Z",
			want:  []Chord{{Mods: ModCtrl | ModAlt, VK: 'Z'}},
		},
		{
			input: "ctrl + shift + f12, alt+space",
			want: []Chord{
				{Mods: ModCtrl | ModShift, VK: 0x7B},
				{Mods: ModAlt, VK: VKSpace},
			},
		},
		{
			input: "Win+Delete",
			want:  []Chord{{Mods: ModWin, VK: VKDelete}},
		},
		{
			input: "Ctrl++",
			want:  []Chord{{Mods: ModCtrl, VK: VKPlus}},
		},
		{
			input: "Ctrl+Shift++",
			want:  []Chord{{Mods: ModCtrl | ModShift, VK: VKPlus}},
		},
		{
			input: "Ctrl+Plus",
			want:  []Chord{{Mods: ModCtrl, VK: VKPlus}},
		},
		{
			input: "Ctrl+,",
			want:  []Chord{{Mods: ModCtrl, VK: VKComma}},
		},
		{
			input: ",",
			want:  []Chord{{VK: VKComma}},
		},
		{
			input: "Ctrl+C,Ctrl+,",
			want: []Chord{
				{Mods: ModCtrl, VK: 'C'},
				{Mods: ModCtrl, VK: VKComma},
			},
		},
		{
			input: "Ctrl+,,Ctrl+C",
			want: []Chord{
				{Mods: ModCtrl, VK: VKComma},
				{Mods: ModCtrl, VK: 'C'},
			},
		},
		{
			input: "Ctrl + +",
			want:  []Chord{{Mods: ModCtrl, VK: VKPlus}},
		},
	}
	for _, tc := range tests {
		got, err := Parse(tc.input)
		if err != nil {
			t.Fatalf(
				"Parse(%q) error: %v", // format
				tc.input,              // args
				err,                   // args
			)
		}
		if len(got) != len(tc.want) {
			t.Fatalf(
				"Parse(%q) = %#v, want %#v", // format
				tc.input,                    // args
				got,                         // args
				tc.want,                     // args
			)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf(
					"Parse(%q)[%d] = %#v, want %#v", // format
					tc.input,                        // args
					i,                               // args
					got[i],                          // args
					tc.want[i],                      // args
				)
			}
		}
	}
}

func TestParseErrors(t *testing.T) {
	for _, input := range []string{
		"Ctrl+",
		"Ctrl+Alt",
		"Ctrl+A+B",
		"Ctrl+Nope",
		"A,B,C",
	} {
		if _, err := Parse(input); err == nil {
			t.Fatalf("Parse(%q) expected error", input)
		}
	}
}
