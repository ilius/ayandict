//go:build windows

package hotkey

import (
	"fmt"
	"log/slog"
	"syscall"
	"time"
)

const (
	WMHotKey               = 0x0312
	modNoRepeat     uint32 = 0x4000
	vkControl       uint32 = 0x11
	vkMenu          uint32 = 0x12
	vkShift         uint32 = 0x10
	vkLWin          uint32 = 0x5B
	vkRWin          uint32 = 0x5C
	keyEventFKeyUp  uint32 = 0x0002
	sequenceTimeout        = 500 * time.Millisecond
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procRegisterHotKey   = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey = user32.NewProc("UnregisterHotKey")
	procKeybdEvent       = user32.NewProc("keybd_event")
	procGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
)

type registeredHotkey struct {
	id    int
	chord Chord
}

type Handler struct {
	hwnd         uintptr
	sequence     []Chord
	sameDouble   bool
	registered   []registeredHotkey
	idToChordIdx map[int]int
	trigger      func()
	waiting      bool
	waitingSince time.Time
}

func Start(hwnd uintptr, hotkey string, trigger func()) (*Handler, error) {
	seq, err := Parse(hotkey)
	if err != nil {
		return nil, err
	}
	if len(seq) == 0 {
		return nil, nil
	}
	h := &Handler{
		hwnd:         hwnd,
		sequence:     seq,
		idToChordIdx: make(map[int]int),
		trigger:      trigger,
	}
	if len(seq) == 2 && seq[0] == seq[1] {
		h.sameDouble = true
	}
	chords := seq
	if h.sameDouble {
		chords = seq[:1]
	}
	const baseID = 0x4A44
	for i, chord := range chords {
		id := baseID + i
		if err := registerHotKey(hwnd, id, chord); err != nil {
			h.Close()
			return nil, err
		}
		h.registered = append(h.registered, registeredHotkey{id: id, chord: chord})
		h.idToChordIdx[id] = i
	}
	return h, nil
}

func (h *Handler) Close() {
	if h == nil {
		return
	}
	for _, r := range h.registered {
		unregisterHotKey(h.hwnd, r.id)
	}
	h.registered = nil
}

func (h *Handler) HandleHotkey(id int) bool {
	if h == nil {
		return false
	}
	chordIdx, ok := h.idToChordIdx[id]
	if !ok {
		return false
	}
	now := time.Now()
	if len(h.sequence) == 2 {
		if h.waiting && now.Sub(h.waitingSince) <= sequenceTimeout &&
			(h.sameDouble || chordIdx == 1) {
			h.waiting = false
			h.trigger()
			return true
		}
		if chordIdx == 0 {
			h.waiting = true
			h.waitingSince = now
			h.passThrough(h.sequence[0])
			return true
		}
		h.passThrough(h.sequence[1])
		return true
	}
	h.scanSelection()
	return true
}

func (h *Handler) scanSelection() {
	// Wait for the user to release the hotkey chord before injecting Ctrl+C,
	// otherwise held Alt/Ctrl/Shift modifiers would affect the injected copy.
	deadline := time.Now().Add(sequenceTimeout)
	for time.Now().Before(deadline) {
		if !h.chordKeysDown(h.sequence[0]) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	h.suspend()
	sendKeyChord(Chord{Mods: ModCtrl, VK: 'C'})
	h.resume()
	// Do not wait for the clipboard here: the focused application may be
	// AyanDict itself, whose event loop is blocked while we are in the native
	// event filter. The caller defers reading the clipboard to a Qt timer.
	h.trigger()
}

func (h *Handler) passThrough(chord Chord) {
	h.suspend()
	sendKeyChord(chord)
	h.resume()
}

func (h *Handler) suspend() {
	for _, r := range h.registered {
		unregisterHotKey(h.hwnd, r.id)
	}
}

func (h *Handler) resume() {
	for _, r := range h.registered {
		if err := registerHotKey(h.hwnd, r.id, r.chord); err != nil {
			slog.Error("hotkey: failed to re-register", "err", err)
		}
	}
}

func (h *Handler) chordKeysDown(chord Chord) bool {
	if isKeyDown(chord.VK) {
		return true
	}
	if chord.Mods&ModAlt != 0 && isKeyDown(vkMenu) {
		return true
	}
	if chord.Mods&ModCtrl != 0 && isKeyDown(vkControl) {
		return true
	}
	if chord.Mods&ModShift != 0 && isKeyDown(vkShift) {
		return true
	}
	if chord.Mods&ModWin != 0 && (isKeyDown(vkLWin) || isKeyDown(vkRWin)) {
		return true
	}
	return false
}

func registerHotKey(hwnd uintptr, id int, chord Chord) error {
	r1, _, err := procRegisterHotKey.Call(
		hwnd,
		uintptr(id),
		uintptr(chord.Mods|modNoRepeat),
		uintptr(chord.VK),
	)
	if r1 == 0 {
		if err == nil || err == syscall.Errno(0) {
			return fmt.Errorf("RegisterHotKey failed for id %d", id)
		}
		return fmt.Errorf("RegisterHotKey failed for id %d: %w", id, err)
	}
	return nil
}

func unregisterHotKey(hwnd uintptr, id int) {
	_, _, _ = procUnregisterHotKey.Call(hwnd, uintptr(id))
}

func sendKeyChord(chord Chord) {
	var emulated []uint32
	if chord.Mods&ModAlt != 0 && !isKeyDown(vkMenu) {
		keybdEvent(vkMenu, false)
		emulated = append(emulated, vkMenu)
	}
	if chord.Mods&ModCtrl != 0 && !isKeyDown(vkControl) {
		keybdEvent(vkControl, false)
		emulated = append(emulated, vkControl)
	}
	if chord.Mods&ModShift != 0 && !isKeyDown(vkShift) {
		keybdEvent(vkShift, false)
		emulated = append(emulated, vkShift)
	}
	if chord.Mods&ModWin != 0 && !isKeyDown(vkLWin) && !isKeyDown(vkRWin) {
		keybdEvent(vkLWin, false)
		emulated = append(emulated, vkLWin)
	}
	keybdEvent(chord.VK, false)
	keybdEvent(chord.VK, true)
	for i := len(emulated) - 1; i >= 0; i-- {
		keybdEvent(emulated[i], true)
	}
}

func keybdEvent(vk uint32, keyUp bool) {
	flags := uintptr(0)
	if keyUp {
		flags = uintptr(keyEventFKeyUp)
	}
	_, _, _ = procKeybdEvent.Call(uintptr(vk), 0, flags, 0)
}

func isKeyDown(vk uint32) bool {
	r1, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return uint32(r1)&0x8000 != 0
}
