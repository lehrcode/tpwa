package runner

import (
	"encoding/binary"
	"strings"

	"github.com/tetratelabs/wazero/api"
)

// runtimeError übersetzt einen Trap in einen Pascal-Laufzeitfehler. Der
// Compiler hinterlegt die Fehlernummer und die Nummer der Fehlerstelle in
// exportierten Globalen (__rt_code, __rt_pos); bei einem echten WASM-Trap
// (Nummer 0) bestimmt die Art des Traps die Nummer. Datei, Zeile und
// Routine kommen aus der Custom Section tpwa.lines. Module bis Version
// 0.10 (tpwa.lines Version 1) haben statt __rt_pos die Globalen
// __rt_file, __rt_line und __rt_func. Für Module ohne __rt_code liefert
// runtimeError nil.
func runtimeError(mod api.Module, wasm []byte, trap error) *RuntimeError {
	code, ok := exportedU32(mod, "__rt_code")
	if !ok {
		return nil
	}
	// RunError setzt Bit 16, damit auch RunError(0) von einem echten Trap
	// (Nummer 0) zu unterscheiden ist.
	e := &RuntimeError{Code: int(code & 0xFFFF)}
	if code == 0 {
		e.Code = trapCode(trap.Error())
	}
	if p, ok := errorPos(mod, wasm); ok && p.line > 0 {
		e.File, e.Line, e.Proc = p.file, p.line, p.proc
	}
	return e
}

func exportedU32(mod api.Module, name string) (uint32, bool) {
	g := mod.ExportedGlobal(name)
	if g == nil {
		return 0, false
	}
	return uint32(g.Get()), true
}

// rtPos ist eine Fehlerstelle mit Namen.
type rtPos struct {
	file string
	line int
	proc string
}

// errorPos liefert die vorgemerkte Stelle des Moduls; false ohne
// tpwa.lines.
func errorPos(mod api.Module, wasm []byte) (rtPos, bool) {
	t, ok := readLines(wasm)
	if !ok {
		return rtPos{}, false
	}
	var file, line, fn uint32
	if id, ok := exportedU32(mod, "__rt_pos"); ok {
		if id == 0 || int(id) > len(t.positions) {
			return rtPos{}, true
		}
		p := t.positions[id-1]
		file, line, fn = p.file, p.line, p.fn
	} else {
		file, _ = exportedU32(mod, "__rt_file")
		line, _ = exportedU32(mod, "__rt_line")
		fn, _ = exportedU32(mod, "__rt_func")
	}
	var p rtPos
	if int(file) < len(t.files) {
		p.file = t.files[file]
	}
	p.line = int(line)
	p.proc = t.funcs[fn]
	return p, true
}

// errorLine liefert die Zeile der vorgemerkten Stelle für _exit (0 =
// unbekannt).
func errorLine(mod api.Module, wasm []byte) uint64 {
	if _, ok := exportedU32(mod, "__rt_pos"); !ok {
		line, _ := exportedU32(mod, "__rt_line")
		return uint64(line)
	}
	p, _ := errorPos(mod, wasm)
	return uint64(p.line)
}

// trapCode ordnet einem WASM-Trap eine TP-Fehlernummer zu.
func trapCode(msg string) int {
	switch {
	case strings.Contains(msg, "integer divide by zero"):
		return 200 // Division by zero
	case strings.Contains(msg, "stack overflow"), strings.Contains(msg, "call stack exhausted"):
		return 202 // Stack overflow
	case strings.Contains(msg, "invalid conversion to integer"), strings.Contains(msg, "integer overflow"):
		return 207 // Invalid floating point operation
	}
	// Speicherzugriff außerhalb des gültigen Bereichs und alles Übrige:
	// wie "General protection fault" in Borland Pascal 7.
	return 216
}

// linesTable ist der Inhalt von tpwa.lines.
type linesTable struct {
	files     []string
	funcs     map[uint32]string
	positions []struct{ file, line, fn uint32 } // ab Version 2
}

// readLines liest Dateinamen, Prozedurnamen und (ab Version 2, Etappe 33)
// die Stellentabelle aus tpwa.lines.
func readLines(wasm []byte) (t linesTable, ok bool) {
	payload, found := customSection(wasm, "tpwa.lines")
	if !found {
		return t, false
	}
	r := reader{b: payload, ok: true}
	version := r.u32()
	if version != 1 && version != 2 {
		return t, false
	}
	n := r.u32()
	for i := uint32(0); i < n && r.ok; i++ {
		t.files = append(t.files, r.name())
	}
	t.funcs = map[uint32]string{}
	n = r.u32()
	for i := uint32(0); i < n && r.ok; i++ {
		idx := r.u32()
		t.funcs[idx] = r.name()
		r.u32() // Datei der Deklaration
		r.u32() // Zeile der Deklaration
	}
	if version == 2 {
		n = r.u32()
		for i := uint32(0); i < n && r.ok; i++ {
			var p struct{ file, line, fn uint32 }
			p.file, p.line, p.fn = r.u32(), r.u32(), r.u32()
			t.positions = append(t.positions, p)
		}
	}
	return t, r.ok
}

// customSection sucht eine Custom Section im Binärmodul.
func customSection(wasm []byte, want string) ([]byte, bool) {
	if len(wasm) < 8 {
		return nil, false
	}
	r := reader{b: wasm[8:], ok: true}
	for r.ok && len(r.b) > 0 {
		id := r.b[0]
		r.b = r.b[1:]
		size := r.u32()
		if !r.ok || int(size) > len(r.b) {
			return nil, false
		}
		body := r.b[:size]
		r.b = r.b[size:]
		if id == 0 {
			sr := reader{b: body, ok: true}
			if name := sr.name(); sr.ok && name == want {
				return sr.b, true
			}
		}
	}
	return nil, false
}

type reader struct {
	b  []byte
	ok bool
}

func (r *reader) u32() uint32 {
	v, n := binary.Uvarint(r.b)
	if n <= 0 {
		r.ok = false
		return 0
	}
	r.b = r.b[n:]
	return uint32(v)
}

func (r *reader) name() string {
	n := r.u32()
	if !r.ok || int(n) > len(r.b) {
		r.ok = false
		return ""
	}
	s := string(r.b[:n])
	r.b = r.b[n:]
	return s
}
