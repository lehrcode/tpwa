package runner

import (
	"encoding/binary"
	"testing"
)

// linesModule baut ein Binärmodul, das nur die Custom Section tpwa.lines
// mit payload enthält.
func linesModule(payload []byte) []byte {
	name := "tpwa.lines"
	body := binary.AppendUvarint(nil, uint64(len(name)))
	body = append(body, name...)
	body = append(body, payload...)
	b := []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00, 0}
	b = binary.AppendUvarint(b, uint64(len(body)))
	return append(b, body...)
}

func uvarints(vs ...any) []byte {
	var b []byte
	for _, v := range vs {
		switch v := v.(type) {
		case int:
			b = binary.AppendUvarint(b, uint64(v))
		case string:
			b = binary.AppendUvarint(b, uint64(len(v)))
			b = append(b, v...)
		}
	}
	return b
}

// tpwa.lines Version 1 (bis 0.10) und Version 2 mit Stellentabelle
// (Etappe 33).
func TestReadLines(t *testing.T) {
	v1 := uvarints(1, 1, "a.pas", 1, 7, "Main", 0, 1)
	tab, ok := readLines(linesModule(v1))
	if !ok || len(tab.files) != 1 || tab.files[0] != "a.pas" || tab.funcs[7] != "Main" || tab.positions != nil {
		t.Errorf("Version 1: %+v, %v", tab, ok)
	}
	v2 := uvarints(2, 2, "a.pas", "b.pas", 2, 7, "Main", 0, 1, 8, "P", 1, 3, 2, 1, 12, 8, 0, 4, 7)
	tab, ok = readLines(linesModule(v2))
	if !ok || len(tab.files) != 2 || tab.funcs[8] != "P" || len(tab.positions) != 2 {
		t.Fatalf("Version 2: %+v, %v", tab, ok)
	}
	if p := tab.positions[0]; p.file != 1 || p.line != 12 || p.fn != 8 {
		t.Errorf("Stelle 1: %+v", p)
	}
	if p := tab.positions[1]; p.file != 0 || p.line != 4 || p.fn != 7 {
		t.Errorf("Stelle 2: %+v", p)
	}
	if _, ok := readLines(linesModule(uvarints(3, 0, 0))); ok {
		t.Error("Version 3 gelesen")
	}
	if _, ok := readLines(linesModule(v2[:len(v2)-1])); ok {
		t.Error("abgeschnittene Tabelle gelesen")
	}
}
