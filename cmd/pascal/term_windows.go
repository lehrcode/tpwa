//go:build windows

package main

import (
	"os"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32              = windows.NewLazySystemDLL("kernel32.dll")
	procPeekConsoleInputW = kernel32.NewProc("PeekConsoleInputW")
	procReadConsoleInputW = kernel32.NewProc("ReadConsoleInputW")
	procPeekNamedPipe     = kernel32.NewProc("PeekNamedPipe")
)

// inputRecord ist INPUT_RECORD mit KEY_EVENT_RECORD.
type inputRecord struct {
	EventType    uint16
	_            uint16
	KeyDown      int32
	RepeatCount  uint16
	VirtualKey   uint16
	ScanCode     uint16
	UnicodeChar  uint16
	ControlState uint32
}

const (
	keyEvent = 0x0001
	vkMenu   = 0x12 // Alt
	altMask  = 0x0003
	ctrlMask = 0x000C
)

// winConsole liest Tasten als Ereignisse der Konsole (ReadConsoleInputW),
// wie die Laufzeit unter win32/win64, und braucht so keinen Raw-Mode:
// ReadConsoleW ohne Zeilenmodus verschluckte Esc, und mit
// ENABLE_VIRTUAL_TERMINAL_INPUT kämen Sequenzen. Eingabe (ReadLn) und
// Tasten teilen den Eingabepuffer der Konsole; Strg+C bleibt ein Signal.
type winConsole struct {
	f    *os.File
	h    windows.Handle
	high uint16 // erster Teil eines Surrogatpaars
}

// openTerminal liefert stdin als Konsole oder nil.
func openTerminal(f *os.File) terminal {
	h := windows.Handle(f.Fd())
	var mode uint32
	if windows.GetConsoleMode(h, &mode) != nil {
		return nil
	}
	return &winConsole{f: f, h: h}
}

func (c *winConsole) Raw() error { return nil }
func (c *winConsole) Restore()   {}

func (c *winConsole) Read(p []byte) (int, error) { return c.f.Read(p) }

// keyChar liefert das Zeichen eines Ereignisses im Format der
// Tastatur-Datei: gedrückte Tasten mit Zeichen außer Alt+Taste (AltGr ist
// Strg+Alt und zählt), dazu das Zeichen von Alt+Ziffernblock beim
// Loslassen von Alt. Pfeile, Umschalttasten, Loslassen, Maus und Fokus
// haben keins.
func keyChar(r *inputRecord) (uint16, bool) {
	if r.EventType != keyEvent || r.UnicodeChar == 0 {
		return 0, false
	}
	if r.KeyDown == 0 {
		return r.UnicodeChar, r.VirtualKey == vkMenu
	}
	if r.ControlState&altMask != 0 && r.ControlState&ctrlMask == 0 {
		return 0, false
	}
	return r.UnicodeChar, true
}

func (c *winConsole) Key() ([]byte, error) {
	for {
		var r inputRecord
		var got uint32
		if ok, _, err := procReadConsoleInputW.Call(uintptr(c.h), uintptr(unsafe.Pointer(&r)), 1, uintptr(unsafe.Pointer(&got))); ok == 0 {
			return nil, err
		}
		u, ok := keyChar(&r)
		if !ok {
			continue
		}
		var ch rune
		switch {
		case utf16.IsSurrogate(rune(u)) && u < 0xDC00:
			c.high = u
			continue
		case utf16.IsSurrogate(rune(u)):
			ch = utf16.DecodeRune(rune(c.high), rune(u))
			c.high = 0
		default:
			ch = rune(u)
		}
		n := max(int(r.RepeatCount), 1)
		if r.KeyDown == 0 {
			n = 1
		}
		var k []byte
		for range n {
			k = utf8.AppendRune(k, ch)
		}
		return k, nil
	}
}

// Ready meldet, ob ein Ereignis mit Zeichen ansteht; Ereignisse ohne
// Zeichen liest es weg, sonst stauten sie sich vor dem nächsten Zeichen.
func (c *winConsole) Ready() bool {
	for {
		var n uint32
		if windows.GetNumberOfConsoleInputEvents(c.h, &n) != nil || n == 0 {
			return false
		}
		var r inputRecord
		var got uint32
		ok, _, _ := procPeekConsoleInputW.Call(uintptr(c.h), uintptr(unsafe.Pointer(&r)), 1, uintptr(unsafe.Pointer(&got)))
		if ok == 0 || got == 0 {
			return false
		}
		if _, ok := keyChar(&r); ok {
			return true
		}
		ok, _, _ = procReadConsoleInputW.Call(uintptr(c.h), uintptr(unsafe.Pointer(&r)), 1, uintptr(unsafe.Pointer(&got)))
		if ok == 0 {
			return false
		}
	}
}

// fileReady meldet ohne Warten, ob f Daten oder das Ende liefert: eine Pipe
// über PeekNamedPipe, alles andere immer.
func fileReady(f *os.File) bool {
	h := windows.Handle(f.Fd())
	if t, err := windows.GetFileType(h); err != nil || t != windows.FILE_TYPE_PIPE {
		return true
	}
	var avail uint32
	ok, _, _ := procPeekNamedPipe.Call(uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(&avail)), 0)
	return ok == 0 || avail > 0 // geschlossene Pipe: Ende
}
