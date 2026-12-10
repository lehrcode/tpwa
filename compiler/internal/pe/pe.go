// Package pe schreibt aus einem obj.File eine PE32- oder PE32+-Datei für
// Windows (Ziele win32/win64, Etappen 23, 30, 36): feste Basisadresse
// 0x400000 (PE32 und seit Etappe 40 auch PE32+) ohne .reloc, die Abschnitte in
// der Reihenfolge des obj.File ab ImageBase + 0x1000, dahinter .idata mit
// den Importen und, falls es Ressourcen gibt (Etappe 30), zuletzt .rsrc.
// Ein Abschnitt .pdata im obj.File wird im Verzeichnis EXCEPTION eingetragen
// (PE32+ Unwind-Daten, Etappe 36). IMAGE_FILE_LARGE_ADDRESS_AWARE ist
// gesetzt, DYNAMICBASE aus.
package pe

import (
	"encoding/binary"
	"fmt"

	"github.com/lehrcode/tpwa/compiler/internal/obj"
)

// Feste Werte des Layouts.
const (
	ImageBase = 0x400000
	// ImageBase64 ist die Basis bei PE32+ (win64): bis Etappe 39
	// 0x140000000, seit Etappe 40 wie PE32, damit Adressen in .data in ein
	// vorzeichenerweitertes disp32 passen (globale Arrays mit Index).
	ImageBase64  = 0x400000
	SectionAlign = 0x1000
	FileAlign    = 0x200
	// FirstSectionVA ist die Adresse des ersten Abschnitts (PE32); dort
	// liegt das Datensegment der IR (ir.Options.DataBase).
	FirstSectionVA = ImageBase + SectionAlign
	// FirstSectionVA64 ist die Adresse des ersten Abschnitts bei PE32+ (win64).
	FirstSectionVA64 = ImageBase64 + SectionAlign
)

// Subsysteme (Feld Subsystem des Optional Header).
const (
	SubsystemGUI     = 2 // IMAGE_SUBSYSTEM_WINDOWS_GUI
	SubsystemConsole = 3 // IMAGE_SUBSYSTEM_WINDOWS_CUI
)

// Options steuert die Ausgabe.
type Options struct {
	// PE64 erzeugt eine PE32+-Datei für AMD64 (win64) statt PE32 (win32).
	PE64      bool
	Subsystem uint16 // 0 = SubsystemConsole
	// StackReserve ist die Größe des Stacks in Byte (SizeOfStackReserve);
	// 0 = 1 MB.
	StackReserve uint64
	// Resources sind die Ressourcen der .exe, geordnet nach SortResources
	// und ohne doppelte Einträge; ohne Ressourcen gibt es keinen
	// Abschnitt .rsrc.
	Resources []Resource
}

func align(v, a int64) int64 { return (v + a - 1) / a * a }

// layout ist ein Abschnitt mit seiner Lage im Speicher und in der Datei.
type layout struct {
	sec          *obj.Section
	data         []byte // Inhalt mit aufgelösten Relocations
	rva          int64
	rawOff, size int64 // size: Bytes in der Datei (vor dem Auffüllen)
}

// Write erzeugt die PE32- oder PE32+-Datei (mit opts.PE64).
func Write(f *obj.File, opts Options) ([]byte, error) {
	if opts.Subsystem == 0 {
		opts.Subsystem = SubsystemConsole
	}
	if opts.StackReserve == 0 {
		opts.StackReserve = 1 << 20
	}
	base := int64(ImageBase)
	optSize := int64(224)
	if opts.PE64 {
		base = ImageBase64
		optSize = 240
	}
	secs := append([]*obj.Section{}, f.Sections...)
	idata := &obj.Section{Name: ".idata", Write: true}
	if len(f.Imports) > 0 {
		secs = append(secs, idata)
	}
	rsrc := &obj.Section{Name: ".rsrc"}
	if len(opts.Resources) > 0 {
		secs = append(secs, rsrc)
	}
	nsec := int64(len(secs))
	headers := align(0x40+4+20+optSize+40*nsec, FileAlign)
	if headers > SectionAlign {
		return nil, fmt.Errorf("pe: zu viele Abschnitte")
	}

	// Lage der Abschnitte im Speicher; .idata wird erst danach gefüllt,
	// braucht aber seine Adresse schon für die Einträge.
	lay := make([]layout, nsec)
	rva := int64(SectionAlign)
	for i, s := range secs {
		lay[i] = layout{sec: s, rva: rva}
		size := s.Size()
		switch s {
		case idata:
			size = importSize(f.Imports, opts.PE64)
		case rsrc:
			size = int64(len(buildRsrc(opts.Resources, 0)))
		}
		rva += align(max(size, 1), SectionAlign)
	}
	iat := map[*obj.Import]int64{}
	var dirImport, dirIAT [2]uint32
	var dirRsrc, dirExcept [2]uint32
	for _, l := range lay {
		switch {
		case l.sec == idata:
			idata.Data, iat, dirImport, dirIAT = buildImports(f.Imports, l.rva, opts.PE64)
		case l.sec == rsrc:
			rsrc.Data = buildRsrc(opts.Resources, uint32(l.rva))
			dirRsrc = [2]uint32{uint32(l.rva), uint32(len(rsrc.Data))}
		case l.sec.Name == ".pdata":
			dirExcept = [2]uint32{uint32(l.rva), uint32(len(l.sec.Data))}
		}
	}
	imageSize := rva

	va := func(r obj.Ref) (int64, error) {
		if r.Import != nil {
			a, ok := iat[r.Import]
			if !ok {
				return 0, fmt.Errorf("pe: Import %s!%s fehlt", r.Import.DLL, r.Import.Name)
			}
			return base + a, nil
		}
		for _, l := range lay {
			if l.sec == r.Sec {
				return base + l.rva + r.Off, nil
			}
		}
		return 0, fmt.Errorf("pe: Abschnitt eines Ziels fehlt")
	}
	// Relocations auflösen (in Kopien der Abschnittsdaten)
	for i := range lay {
		s := lay[i].sec
		data := append([]byte{}, s.Data...)
		for _, r := range s.Relocs {
			target, err := va(r.Target)
			if err != nil {
				return nil, err
			}
			at := r.Off
			switch r.Kind {
			case obj.Abs32:
				old := int64(int32(binary.LittleEndian.Uint32(data[at:])))
				if v := target + old; opts.PE64 && (v < 0 || v > 0x7FFFFFFF) {
					// PE32+: der Prozessor erweitert disp32/imm32 mit Vorzeichen
					return nil, fmt.Errorf("pe: absolute 32-Bit-Adresse %#x über 2 GB", v)
				}
				binary.LittleEndian.PutUint32(data[at:], uint32(target+old))
			case obj.Rel32:
				old := int64(int32(binary.LittleEndian.Uint32(data[at:])))
				here := base + lay[i].rva + at + 4
				binary.LittleEndian.PutUint32(data[at:], uint32(target+old-here))
			case obj.Abs64:
				old := int64(binary.LittleEndian.Uint64(data[at:]))
				binary.LittleEndian.PutUint64(data[at:], uint64(target+old))
			case obj.RVA32:
				old := int64(int32(binary.LittleEndian.Uint32(data[at:])))
				binary.LittleEndian.PutUint32(data[at:], uint32(target-base+old))
			}
		}
		if s.Name == ".pdata" {
			if err := checkPData(data); err != nil {
				return nil, err
			}
		}
		lay[i].data = data
	}

	// Lage in der Datei
	off := headers
	for i := range lay {
		lay[i].size = int64(len(lay[i].data))
		if lay[i].size > 0 {
			lay[i].rawOff = off
			off += align(lay[i].size, FileAlign)
		}
	}
	out := make([]byte, off)

	// DOS-Kopf: nur MZ und der Verweis auf den PE-Kopf
	copy(out, "MZ")
	le := binary.LittleEndian
	le.PutUint32(out[0x3C:], 0x40)
	p := int64(0x40)
	copy(out[p:], "PE\x00\x00")
	p += 4
	// COFF-Kopf
	if opts.PE64 {
		le.PutUint16(out[p:], 0x8664) // AMD64
	} else {
		le.PutUint16(out[p:], 0x14C) // i386
	}
	le.PutUint16(out[p+2:], uint16(nsec))
	le.PutUint16(out[p+16:], uint16(optSize))
	// EXECUTABLE_IMAGE | RELOCS_STRIPPED | LARGE_ADDRESS_AWARE (+ 32BIT_MACHINE für PE32)
	chars := uint16(0x0002 | 0x0001 | 0x0020)
	if !opts.PE64 {
		chars |= 0x0100
	}
	le.PutUint16(out[p+18:], chars)
	p += 20
	// Optional Header (PE32 bzw. PE32+)
	o := out[p:]
	var codeSize, dataSize, baseCode, baseData int64
	for _, l := range lay {
		raw := align(l.size, FileAlign)
		if l.sec.Exec {
			codeSize += raw
			if baseCode == 0 {
				baseCode = l.rva
			}
		} else {
			dataSize += raw
			if baseData == 0 {
				baseData = l.rva
			}
		}
	}
	entry, err := va(f.Entry)
	if err != nil {
		return nil, err
	}
	o[2] = 1 // Linker-Version 1.0
	le.PutUint32(o[4:], uint32(codeSize))
	le.PutUint32(o[8:], uint32(dataSize))
	le.PutUint32(o[16:], uint32(entry-base))
	le.PutUint32(o[20:], uint32(baseCode))
	le.PutUint32(o[32:], SectionAlign)
	le.PutUint32(o[36:], FileAlign)
	le.PutUint32(o[56:], uint32(imageSize))
	le.PutUint32(o[60:], uint32(headers))
	le.PutUint16(o[68:], opts.Subsystem)
	le.PutUint16(o[70:], 0x8000|0x0100) // TERMINAL_SERVER_AWARE | NX_COMPAT (kein DYNAMICBASE)
	var dir []byte
	if opts.PE64 {
		le.PutUint16(o[0:], 0x20B) // PE32+
		le.PutUint64(o[24:], uint64(base))
		le.PutUint16(o[40:], 6) // Betriebssystem 6.1 (Windows 7)
		le.PutUint16(o[42:], 1)
		le.PutUint16(o[48:], 6) // Subsystem-Version 6.1
		le.PutUint16(o[50:], 1)
		le.PutUint64(o[72:], opts.StackReserve)
		le.PutUint64(o[80:], 0x1000)
		le.PutUint64(o[88:], 0x100000)
		le.PutUint64(o[96:], 0x1000)
		le.PutUint32(o[108:], 16)
		dir = o[112:]
	} else {
		le.PutUint16(o[0:], 0x10B) // PE32
		le.PutUint32(o[24:], uint32(baseData))
		le.PutUint32(o[28:], uint32(base))
		le.PutUint16(o[40:], 5) // Betriebssystem 5.0 (Windows 2000)
		le.PutUint16(o[48:], 5) // Subsystem-Version 5.0
		le.PutUint32(o[72:], uint32(opts.StackReserve))
		le.PutUint32(o[76:], 0x1000)
		le.PutUint32(o[80:], 0x100000)
		le.PutUint32(o[84:], 0x1000)
		le.PutUint32(o[92:], 16)
		dir = o[96:]
	}
	le.PutUint32(dir[1*8:], dirImport[0])
	le.PutUint32(dir[1*8+4:], dirImport[1])
	le.PutUint32(dir[2*8:], dirRsrc[0])
	le.PutUint32(dir[2*8+4:], dirRsrc[1])
	le.PutUint32(dir[3*8:], dirExcept[0])
	le.PutUint32(dir[3*8+4:], dirExcept[1])
	le.PutUint32(dir[12*8:], dirIAT[0])
	le.PutUint32(dir[12*8+4:], dirIAT[1])
	p += optSize
	// Abschnittsköpfe
	for _, l := range lay {
		h := out[p:]
		copy(h[0:8], l.sec.Name)
		le.PutUint32(h[8:], uint32(max(l.sec.Size(), 1)))
		le.PutUint32(h[12:], uint32(l.rva))
		le.PutUint32(h[16:], uint32(align(l.size, FileAlign)))
		le.PutUint32(h[20:], uint32(l.rawOff))
		var ch uint32 = 0x40000000 // MEM_READ
		if l.sec.Exec {
			ch |= 0x20 | 0x20000000 // CNT_CODE | MEM_EXECUTE
		} else {
			ch |= 0x40 // CNT_INITIALIZED_DATA
		}
		if l.sec.Write {
			ch |= 0x80000000 // MEM_WRITE
		}
		le.PutUint32(h[36:], ch)
		p += 40
		copy(out[l.rawOff:], l.data)
	}
	return out, nil
}

// dlls liefert die Bibliotheken in der Reihenfolge ihres ersten Imports und
// je Bibliothek ihre Importe.
func dlls(imports []*obj.Import) ([]string, map[string][]*obj.Import) {
	var order []string
	by := map[string][]*obj.Import{}
	for _, im := range imports {
		if _, ok := by[im.DLL]; !ok {
			order = append(order, im.DLL)
		}
		by[im.DLL] = append(by[im.DLL], im)
	}
	return order, by
}

// checkPData prüft, dass .pdata aus gültigen, streng aufsteigend sortierten
// RUNTIME_FUNCTION-Einträgen zu je 12 Byte besteht (BeginRVA < EndRVA).
func checkPData(data []byte) error {
	if len(data)%12 != 0 {
		return fmt.Errorf("pe: .pdata-Größe %d kein Vielfaches von 12", len(data))
	}
	var prevEnd uint32
	for off := 0; off < len(data); off += 12 {
		begin := binary.LittleEndian.Uint32(data[off:])
		end := binary.LittleEndian.Uint32(data[off+4:])
		if begin >= end {
			return fmt.Errorf("pe: .pdata-Eintrag %d ungültig (%x >= %x)", off/12, begin, end)
		}
		if off > 0 && begin < prevEnd {
			return fmt.Errorf("pe: .pdata nicht sortiert (%x < %x)", begin, prevEnd)
		}
		prevEnd = end
	}
	return nil
}

// importSize ist die Größe von .idata (siehe buildImports).
func importSize(imports []*obj.Import, pe64 bool) int64 {
	data, _, _, _ := buildImports(imports, 0, pe64)
	return int64(len(data))
}

// buildImports legt den Inhalt von .idata an der Adresse base (RVA) an:
// zuerst alle Importadressentabellen (IAT) hintereinander, dann die
// Import-Deskriptoren, die Import-Lookup-Tabellen und die Namen. Es liefert
// die RVA jedes IAT-Eintrags und die Datenverzeichnisse Import und IAT.
// Bei PE32+ sind IAT- und ILT-Einträge 8 Byte breit (Ordinal-Bit 63).
func buildImports(imports []*obj.Import, base int64, pe64 bool) ([]byte, map[*obj.Import]int64, [2]uint32, [2]uint32) {
	order, by := dlls(imports)
	le := binary.LittleEndian
	entrySize := int64(4)
	if pe64 {
		entrySize = 8
	}
	var iatSize int64
	for _, d := range order {
		iatSize += entrySize * int64(len(by[d])+1)
	}
	descOff := iatSize
	descSize := 20 * int64(len(order)+1)
	iltOff := descOff + descSize
	namesOff := iltOff + iatSize // ILTs sind so groß wie die IATs

	// Namen: Hint/Name-Einträge und DLL-Namen
	var names []byte
	hint := map[*obj.Import]int64{}
	dllName := map[string]int64{}
	for _, d := range order {
		for _, im := range by[d] {
			if im.Ordinal != 0 {
				continue
			}
			if len(names)%2 != 0 {
				names = append(names, 0)
			}
			hint[im] = namesOff + int64(len(names))
			names = append(names, 0, 0) // Hint 0
			names = append(names, im.Name...)
			names = append(names, 0)
		}
	}
	for _, d := range order {
		dllName[d] = namesOff + int64(len(names))
		names = append(names, d...)
		names = append(names, 0)
	}
	data := make([]byte, namesOff+int64(len(names)))
	copy(data[namesOff:], names)

	slot := map[*obj.Import]int64{}
	at := int64(0)
	for i, d := range order {
		iatStart := at
		for _, im := range by[d] {
			slot[im] = base + at
			if pe64 {
				var v uint64
				if im.Ordinal != 0 {
					v = 1<<63 | uint64(im.Ordinal)
				} else {
					v = uint64(base + hint[im])
				}
				le.PutUint64(data[at:], v)        // IAT
				le.PutUint64(data[iltOff+at:], v) // ILT
			} else {
				var v uint32
				if im.Ordinal != 0 {
					v = 1<<31 | uint32(im.Ordinal)
				} else {
					v = uint32(base + hint[im])
				}
				le.PutUint32(data[at:], v)        // IAT
				le.PutUint32(data[iltOff+at:], v) // ILT
			}
			at += entrySize
		}
		at += entrySize // Nullwort am Ende je Bibliothek
		desc := data[descOff+20*int64(i):]
		le.PutUint32(desc[0:], uint32(base+iltOff+iatStart)) // OriginalFirstThunk
		le.PutUint32(desc[12:], uint32(base+dllName[d]))     // Name
		le.PutUint32(desc[16:], uint32(base+iatStart))       // FirstThunk
	}
	return data, slot, [2]uint32{uint32(base + descOff), uint32(descSize)}, [2]uint32{uint32(base), uint32(iatSize)}
}
