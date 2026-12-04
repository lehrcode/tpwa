package pe

import (
	"bytes"
	stdpe "debug/pe"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"unicode/utf16"
)

// readRsrc liest den Ressourcenbaum aus sec (an der Adresse rva) zurück und
// prüft dabei Reihenfolge und Ausrichtung.
func readRsrc(t *testing.T, sec []byte, rva uint32) []Resource {
	t.Helper()
	le := binary.LittleEndian
	var out []Resource
	var walk func(off uint32, depth int, path []ResID)
	walk = func(off uint32, depth int, path []ResID) {
		named, numbered := int(le.Uint16(sec[off+12:])), int(le.Uint16(sec[off+14:]))
		var prev *ResID
		for i := range named + numbered {
			e := sec[off+16+8*uint32(i):]
			nameField, dataField := le.Uint32(e), le.Uint32(e[4:])
			var id ResID
			if nameField&0x80000000 != 0 {
				if i >= named {
					t.Fatalf("Name nach Nummern in Ebene %d", depth)
				}
				p := nameField &^ 0x80000000
				n := uint32(le.Uint16(sec[p:]))
				u := make([]uint16, n)
				for k := range n {
					u[k] = le.Uint16(sec[p+2+2*k:])
				}
				id.Name = string(utf16.Decode(u))
			} else {
				if i < named {
					t.Fatalf("Nummer unter den Namen in Ebene %d", depth)
				}
				id.Num = uint16(nameField)
			}
			if prev != nil && lessID(*prev, id) >= 0 {
				t.Fatalf("Ebene %d nicht aufsteigend: %v vor %v", depth, *prev, id)
			}
			prev = &id
			p := append(append([]ResID{}, path...), id)
			if depth < 2 {
				if dataField&0x80000000 == 0 {
					t.Fatalf("Blatt in Ebene %d", depth)
				}
				walk(dataField&^0x80000000, depth+1, p)
				continue
			}
			if dataField&0x80000000 != 0 {
				t.Fatal("Verzeichnis in Ebene 3")
			}
			at, size := le.Uint32(sec[dataField:])-rva, le.Uint32(sec[dataField+4:])
			if at%8 != 0 {
				t.Errorf("Daten bei %d nicht auf 8 Byte ausgerichtet", at)
			}
			out = append(out, Resource{Type: p[0], Name: p[1], Lang: p[2].Num, Data: sec[at : at+size]})
		}
	}
	walk(0, 0, nil)
	return out
}

func show(res []Resource) string {
	var b strings.Builder
	for _, r := range res {
		fmt.Fprintf(&b, "%s/%s/%d:%x\n", TypeString(r.Type), r.Name, r.Lang, r.Data)
	}
	return b.String()
}

func sample() []Resource {
	res := []Resource{
		{Type: ResID{Num: 10}, Name: ResID{Num: 300}, Data: []byte{1, 2, 3}},
		{Type: ResID{Name: "TEXT"}, Name: ResID{Name: "gruss"}, Lang: 0x409, Data: []byte("hallo")},
		{Type: ResID{Num: RTGroupIcon}, Name: ResID{Name: "MAINICON"}, Data: []byte{9}},
		{Type: ResID{Num: 10}, Name: ResID{Name: "ABC"}, Data: []byte{4}},
		{Type: ResID{Name: "TEXT"}, Name: ResID{Name: "gruss"}, Lang: 0x407, Data: []byte("hallo!")},
		{Type: ResID{Num: 10}, Name: ResID{Num: 5}, Data: []byte{}},
	}
	SortResources(res)
	return res
}

func TestSortResources(t *testing.T) {
	want := "TEXT/gruss/1031:68616c6c6f21\nTEXT/gruss/1033:68616c6c6f\nRT_RCDATA/ABC/0:04\n" +
		"RT_RCDATA/5/0:\nRT_RCDATA/300/0:010203\nRT_GROUP_ICON/MAINICON/0:09\n"
	if got := show(sample()); got != want {
		t.Errorf("\n got: %s\nwant: %s", got, want)
	}
}

// TestRsrcBytes prüft den Baum für eine kleine Eingabe Byte für Byte.
func TestRsrcBytes(t *testing.T) {
	res := []Resource{
		{Type: ResID{Name: "T"}, Name: ResID{Num: 1}, Data: []byte{0xAA}},
		{Type: ResID{Num: 10}, Name: ResID{Num: 2}, Lang: 7, Data: []byte{0xBB, 0xCC}},
	}
	got := hex.EncodeToString(buildRsrc(res, 0x1000))
	want := "" +
		// Wurzel (0x00): 1 benannter, 1 nummerierter Typ
		"000000000000000000000000" + "01000100" +
		"a0000080" + "20000080" + // "T" (Name bei 0xa0) → Verzeichnis bei 0x20
		"0a000000" + "38000080" + // 10 → Verzeichnis bei 0x38
		// Typ T (0x20): Name 1 → 0x50
		"000000000000000000000000" + "00000100" + "01000000" + "50000080" +
		// Typ 10 (0x38): Name 2 → 0x68
		"000000000000000000000000" + "00000100" + "02000000" + "68000080" +
		// Sprachen (0x50, 0x68) → Blätter 0x80, 0x90
		"000000000000000000000000" + "00000100" + "00000000" + "80000000" +
		"000000000000000000000000" + "00000100" + "07000000" + "90000000" +
		// Blätter: RVA, Größe, Codepage, reserviert
		"a8100000" + "01000000" + "00000000" + "00000000" +
		"b0100000" + "02000000" + "00000000" + "00000000" +
		// Name "T" (0xa0), danach Daten auf 8 Byte ausgerichtet
		"01005400" + "00000000" +
		"aa00000000000000" + "bbcc"
	if got != want {
		t.Errorf("\n got: %s\nwant: %s", got, want)
	}
}

func TestRsrcRoundTrip(t *testing.T) {
	data, err := os.ReadFile("../../../testdata/etappe30/test.res")
	if err != nil {
		t.Fatal(err)
	}
	res, err := ParseRes(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range sample() {
		if r.Name.Num != 300 { // gibt es schon in test.res
			res = append(res, r)
		}
	}
	SortResources(res)
	sec := buildRsrc(res, 0x5000)
	// gruss und GRUSS sind derselbe Name; im Baum steht die erste Schreibung
	if got, want := show(readRsrc(t, sec, 0x5000)), show(res); !strings.EqualFold(got, want) {
		t.Errorf("Rundweg\n got: %s\nwant: %s", got, want)
	}
	if !strings.Contains(show(res), "TEXT/GRUSS/0:") || !strings.Contains(show(res), "RT_STRING/1/0:") {
		t.Errorf("Inhalt von test.res:\n%s", show(res))
	}
}

func TestWriteResources(t *testing.T) {
	b, err := Write(mini(), Options{Resources: sample()})
	if err != nil {
		t.Fatal(err)
	}
	p, err := stdpe.NewFile(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	last := p.Sections[len(p.Sections)-1]
	if last.Name != ".rsrc" || last.Characteristics != 0x40000040 {
		t.Fatalf("letzter Abschnitt %s mit %x", last.Name, last.Characteristics)
	}
	dir := p.OptionalHeader.(*stdpe.OptionalHeader32).DataDirectory[stdpe.IMAGE_DIRECTORY_ENTRY_RESOURCE]
	if dir.VirtualAddress != last.VirtualAddress || dir.Size != last.VirtualSize {
		t.Errorf("Datenverzeichnis %+v, Abschnitt bei %x mit %d Byte", dir, last.VirtualAddress, last.VirtualSize)
	}
	sec, _ := last.Data()
	if got, want := show(readRsrc(t, sec, last.VirtualAddress)), show(sample()); got != want {
		t.Errorf("\n got: %s\nwant: %s", got, want)
	}

	// ohne Ressourcen kein .rsrc und kein Eintrag im Datenverzeichnis
	b, err = Write(mini(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	p, _ = stdpe.NewFile(bytes.NewReader(b))
	if p.Section(".rsrc") != nil {
		t.Error(".rsrc ohne Ressourcen")
	}
	if dir := p.OptionalHeader.(*stdpe.OptionalHeader32).DataDirectory[stdpe.IMAGE_DIRECTORY_ENTRY_RESOURCE]; dir.VirtualAddress != 0 {
		t.Errorf("Datenverzeichnis %+v", dir)
	}
}

func TestParseResErrors(t *testing.T) {
	good, err := os.ReadFile("../../../testdata/etappe30/test.res")
	if err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct {
		data []byte
		want string
	}{
		"leer":          {nil, "not a 32-bit resource file"},
		"16 bit":        {[]byte{0xFF, 3, 0, 0xFF, 1, 0, 0x30, 0x10, 4, 0, 0, 0, 1, 2, 3, 4}, "16-bit resource file"},
		"abgeschnitten": {good[:len(good)-4], "exceeds the file"},
		"text":          {[]byte("MAINICON ICON prog.ico\r\n MAINICON ICON prog.ico"), "not a 32-bit"},
	} {
		_, err := ParseRes(tt.data)
		if !errors.Is(err, ErrInvalidResource) || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: %v, want %q", name, err, tt.want)
		}
	}
}

func TestParseIcon(t *testing.T) {
	data, err := os.ReadFile("../../../testdata/etappe30/test.ico")
	if err != nil {
		t.Fatal(err)
	}
	ic, err := ParseIcon(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(ic.Images) != 3 || !bytes.HasPrefix(ic.Images[2], []byte("\x89PNG")) {
		t.Fatalf("%d Bilder", len(ic.Images))
	}
	g := ic.Group([]uint16{4, 5, 7})
	le := binary.LittleEndian
	if le.Uint16(g[2:]) != 1 || le.Uint16(g[4:]) != 3 || len(g) != 6+3*14 {
		t.Fatalf("Gruppe %x", g)
	}
	for i, id := range []uint16{4, 5, 7} {
		e := g[6+14*i:]
		if le.Uint16(e[12:]) != id || int(le.Uint32(e[8:])) != len(ic.Images[i]) {
			t.Errorf("Eintrag %d: %x", i, e[:14])
		}
	}
	if g[6+28] != 48 || le.Uint16(g[6+28+6:]) != 32 {
		t.Errorf("PNG-Eintrag %x", g[6+28:6+42])
	}
	for name, bad := range map[string][]byte{
		"leer":          nil,
		"kein symbol":   []byte("\x00\x00\x02\x00\x01\x00"),
		"ohne bilder":   []byte("\x00\x00\x01\x00\x00\x00"),
		"abgeschnitten": data[:len(data)-10],
		"kein bild":     append(append([]byte{}, data[:6+48]...), bytes.Repeat([]byte{1}, len(data)-6-48)...),
	} {
		if _, err := ParseIcon(bad); !errors.Is(err, ErrInvalidResource) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCheckManifest(t *testing.T) {
	if err := CheckManifest([]byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0"><x/></assembly>`)); err != nil {
		t.Error(err)
	}
	for _, bad := range []string{"", "<a>", "<a></b>", "text", "<a/><b/>"} {
		if err := CheckManifest([]byte(bad)); !errors.Is(err, ErrInvalidResource) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}
