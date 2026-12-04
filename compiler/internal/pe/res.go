package pe

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf16"
)

// Ressourcentypen (RT_…), soweit der Compiler sie selbst erzeugt oder nennt.
const (
	RTIcon      = 3  // RT_ICON
	RTGroupIcon = 14 // RT_GROUP_ICON
	RTManifest  = 24 // RT_MANIFEST
)

// ResID ist Typ oder Name einer Ressource: eine Nummer (Name leer) oder eine
// Zeichenkette.
type ResID struct {
	Num  uint16
	Name string
}

// IsName meldet, ob id eine Zeichenkette ist.
func (id ResID) IsName() bool { return id.Name != "" }

// key ist id für Vergleiche: Namen ohne Rücksicht auf Groß-/Kleinschreibung
// bei ASCII (wie FindResource).
func (id ResID) key() string { return strings.ToUpper(id.Name) }

// String formatiert id für Meldungen: Namen unverändert, bekannte Typnummern
// mit ihrem RT_-Namen nur über TypeString.
func (id ResID) String() string {
	if id.IsName() {
		return id.Name
	}
	return strconv.Itoa(int(id.Num))
}

var rtNames = map[uint16]string{
	1: "RT_CURSOR", 2: "RT_BITMAP", 3: "RT_ICON", 4: "RT_MENU", 5: "RT_DIALOG",
	6: "RT_STRING", 7: "RT_FONTDIR", 8: "RT_FONT", 9: "RT_ACCELERATOR", 10: "RT_RCDATA",
	11: "RT_MESSAGETABLE", 12: "RT_GROUP_CURSOR", 14: "RT_GROUP_ICON", 16: "RT_VERSION",
	17: "RT_DLGINCLUDE", 19: "RT_PLUGPLAY", 20: "RT_VXD", 21: "RT_ANICURSOR",
	22: "RT_ANIICON", 23: "RT_HTML", 24: "RT_MANIFEST",
}

// TypeString formatiert einen Ressourcentyp für Meldungen (RT_ICON, 300, TEXT).
func TypeString(id ResID) string {
	if s, ok := rtNames[id.Num]; ok && !id.IsName() {
		return s
	}
	return id.String()
}

// Resource ist eine Ressource der .exe.
type Resource struct {
	Type, Name ResID
	Lang       uint16
	Data       []byte
	// Source nennt die Herkunft für Meldungen (Dateiname).
	Source string
}

// less ordnet Ressourcen wie der Verzeichnisbaum: Typ, Name, Sprache; in
// jeder Ebene Namen vor Nummern.
func lessID(a, b ResID) int {
	switch {
	case a.IsName() && !b.IsName():
		return -1
	case !a.IsName() && b.IsName():
		return 1
	case a.IsName():
		return strings.Compare(a.key(), b.key())
	}
	return int(a.Num) - int(b.Num)
}

func sameID(a, b ResID) bool { return lessID(a, b) == 0 }

// ErrInvalidResource kennzeichnet ungültige Ressourcendateien (.res, .ico,
// Manifest); der Text der Fehler nennt den Grund.
var ErrInvalidResource = errors.New("invalid resource")

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidResource, fmt.Sprintf(format, args...))
}

// resMagic ist der leere erste Eintrag jeder 32-Bit-.res-Datei.
var resMagic = []byte{0, 0, 0, 0, 0x20, 0, 0, 0, 0xFF, 0xFF, 0, 0, 0xFF, 0xFF, 0, 0}

// ParseRes liest eine 32-Bit-.res-Datei (rc.exe, windres -O res, brcc32).
// Typen und Inhalte werden nicht geprüft, nur übernommen.
func ParseRes(data []byte) ([]Resource, error) {
	if len(data) < 32 || !bytes.Equal(data[:16], resMagic) {
		if len(data) > 0 && data[0] == 0xFF {
			return nil, invalid("16-bit resource file (Windows 3.x) is not supported")
		}
		return nil, invalid("not a 32-bit resource file")
	}
	le := binary.LittleEndian
	var out []Resource
	for off, first := 0, true; off < len(data); first = false {
		if len(data)-off < 8 {
			return nil, invalid("truncated entry at offset %d", off)
		}
		dataSize := int64(le.Uint32(data[off:]))
		headerSize := int64(le.Uint32(data[off+4:]))
		end := int64(off) + headerSize + dataSize
		if headerSize < 24 || end > int64(len(data)) {
			return nil, invalid("entry at offset %d exceeds the file", off)
		}
		hdr := data[off : off+int(headerSize)]
		p := 8
		typ, ok := readResID(hdr, &p)
		if !ok {
			return nil, invalid("bad type in entry at offset %d", off)
		}
		name, ok := readResID(hdr, &p)
		if !ok {
			return nil, invalid("bad name in entry at offset %d", off)
		}
		p = (p + 3) &^ 3
		if p+16 > len(hdr) {
			return nil, invalid("header too short in entry at offset %d", off)
		}
		lang := le.Uint16(hdr[p+6:])
		body := data[off+int(headerSize) : end]
		if !first {
			if !typ.IsName() && typ.Num == 0 {
				return nil, invalid("resource type 0 in entry at offset %d", off)
			}
			out = append(out, Resource{Type: typ, Name: name, Lang: lang, Data: body})
		}
		off = int((end + 3) &^ 3)
	}
	return out, nil
}

// readResID liest Typ oder Name im Kopf eines .res-Eintrags: 0xFFFF und eine
// Nummer oder eine mit 0 beendete UTF-16-Zeichenkette.
func readResID(hdr []byte, p *int) (ResID, bool) {
	le := binary.LittleEndian
	if *p+4 > len(hdr) {
		return ResID{}, false
	}
	if le.Uint16(hdr[*p:]) == 0xFFFF {
		id := ResID{Num: le.Uint16(hdr[*p+2:])}
		*p += 4
		return id, true
	}
	var u []uint16
	for {
		if *p+2 > len(hdr) {
			return ResID{}, false
		}
		c := le.Uint16(hdr[*p:])
		*p += 2
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	if len(u) == 0 {
		return ResID{}, false
	}
	return ResID{Name: string(utf16.Decode(u))}, true
}

// Icon ist eine zerlegte .ico-Datei: die Bilder (für RT_ICON) und je Bild
// der Eintrag des Gruppenverzeichnisses ohne Nummer (GRPICONDIRENTRY, 12 Byte).
type Icon struct {
	Images  [][]byte
	entries [][]byte
}

// ParseIcon zerlegt eine .ico-Datei (ICONDIR, ICONDIRENTRY je Bild). Bilder
// dürfen BMP (DIB ohne Dateikopf) oder PNG sein.
func ParseIcon(data []byte) (*Icon, error) {
	le := binary.LittleEndian
	if len(data) < 6 || le.Uint16(data) != 0 || le.Uint16(data[2:]) != 1 {
		return nil, invalid("not an icon file")
	}
	n := int(le.Uint16(data[4:]))
	if n == 0 {
		return nil, invalid("icon file without images")
	}
	if 6+16*n > len(data) {
		return nil, invalid("icon directory exceeds the file")
	}
	ic := &Icon{}
	for i := range n {
		e := data[6+16*i : 6+16*i+16]
		size, at := int64(le.Uint32(e[8:])), int64(le.Uint32(e[12:]))
		if size == 0 || at+size > int64(len(data)) {
			return nil, invalid("image %d exceeds the file", i+1)
		}
		img := data[at : at+size]
		entry := append([]byte{}, e[:12]...) // bis einschließlich bytesInRes
		// Ebenen und Farbtiefe fehlen in manchen Dateien; Windows wählt
		// das Bild danach aus, also aus dem Bild selbst ergänzen.
		planes, bits := le.Uint16(e[4:]), le.Uint16(e[6:])
		switch {
		case bytes.HasPrefix(img, []byte("\x89PNG")):
			if bits == 0 {
				planes, bits = 1, 32
			}
		case len(img) >= 40 && (le.Uint32(img) == 40 || le.Uint32(img) == 108 || le.Uint32(img) == 124):
			// BITMAPINFOHEADER, BITMAPV4HEADER oder BITMAPV5HEADER
			if bits == 0 {
				planes, bits = le.Uint16(img[12:]), le.Uint16(img[14:])
			}
		default:
			return nil, invalid("image %d is neither BMP nor PNG", i+1)
		}
		le.PutUint16(entry[4:], planes)
		le.PutUint16(entry[6:], bits)
		ic.Images = append(ic.Images, img)
		ic.entries = append(ic.entries, entry)
	}
	return ic, nil
}

// Group liefert den Inhalt der RT_GROUP_ICON-Ressource (GRPICONDIR mit
// GRPICONDIRENTRY); ids sind die Nummern der RT_ICON-Ressourcen der Bilder.
func (ic *Icon) Group(ids []uint16) []byte {
	le := binary.LittleEndian
	out := make([]byte, 6, 6+14*len(ids))
	le.PutUint16(out[2:], 1)
	le.PutUint16(out[4:], uint16(len(ids)))
	for i, id := range ids {
		out = append(out, ic.entries[i]...)
		out = le.AppendUint16(out, id)
	}
	return out
}

// CheckManifest prüft, ob data wohlgeformtes XML mit einem Wurzelelement ist.
func CheckManifest(data []byte) error {
	d := xml.NewDecoder(bytes.NewReader(data))
	// Nur die Form zählt; andere Zeichensätze als UTF-8 nicht umwandeln.
	d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	roots, depth := 0, 0
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return invalid("manifest is not well-formed XML: %v", err)
		}
		switch tok.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
			}
			depth++
		case xml.EndElement:
			depth--
		}
	}
	if roots != 1 {
		return invalid("manifest needs exactly one root element")
	}
	return nil
}
