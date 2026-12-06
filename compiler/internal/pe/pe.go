// Package pe schreibt aus einem obj.File eine PE32-Datei für Windows
// (Ziel win32, Etappe 23): feste Basisadresse 0x400000 ohne .reloc, die
// Abschnitte in der Reihenfolge des obj.File ab ImageBase + 0x1000, dahinter
// ein Abschnitt .idata mit den Importen und, falls es Ressourcen gibt
// (Etappe 30), zuletzt .rsrc. IMAGE_FILE_LARGE_ADDRESS_AWARE ist gesetzt,
// damit 32-Bit-Programme unter 64-Bit-Windows bis zu 4 GB Adressraum nutzen
// können (Adressen sind vorzeichenlose 32-Bit-Werte).
package pe

import (
	"encoding/binary"
	"fmt"

	"github.com/lehrcode/tpwa/compiler/internal/obj"
)

// Feste Werte des Layouts.
const (
	ImageBase    = 0x400000
	SectionAlign = 0x1000
	FileAlign    = 0x200
	// FirstSectionVA ist die Adresse des ersten Abschnitts; dort liegt das
	// Datensegment der IR (ir.Options.DataBase).
	FirstSectionVA = ImageBase + SectionAlign
)

// Subsysteme (Feld Subsystem des Optional Header).
const (
	SubsystemGUI     = 2 // IMAGE_SUBSYSTEM_WINDOWS_GUI
	SubsystemConsole = 3 // IMAGE_SUBSYSTEM_WINDOWS_CUI
)

// Options steuert die Ausgabe.
type Options struct {
	Subsystem uint16 // 0 = SubsystemConsole
	// StackReserve ist die Größe des Stacks in Byte (SizeOfStackReserve);
	// 0 = 1 MB.
	StackReserve uint32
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

// Write erzeugt die PE32-Datei.
func Write(f *obj.File, opts Options) ([]byte, error) {
	if opts.Subsystem == 0 {
		opts.Subsystem = SubsystemConsole
	}
	if opts.StackReserve == 0 {
		opts.StackReserve = 1 << 20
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
	headers := align(0x40+4+20+224+40*nsec, FileAlign)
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
			size = importSize(f.Imports)
		case rsrc:
			size = int64(len(buildRsrc(opts.Resources, 0)))
		}
		rva += align(max(size, 1), SectionAlign)
	}
	iat := map[*obj.Import]int64{}
	var dirImport, dirIAT [2]uint32
	var dirRsrc [2]uint32
	for _, l := range lay {
		switch l.sec {
		case idata:
			idata.Data, iat, dirImport, dirIAT = buildImports(f.Imports, l.rva)
		case rsrc:
			rsrc.Data = buildRsrc(opts.Resources, uint32(l.rva))
			dirRsrc = [2]uint32{uint32(l.rva), uint32(len(rsrc.Data))}
		}
	}
	imageSize := rva

	va := func(r obj.Ref) (int64, error) {
		if r.Import != nil {
			a, ok := iat[r.Import]
			if !ok {
				return 0, fmt.Errorf("pe: Import %s!%s fehlt", r.Import.DLL, r.Import.Name)
			}
			return ImageBase + a, nil
		}
		for _, l := range lay {
			if l.sec == r.Sec {
				return ImageBase + l.rva + r.Off, nil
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
			old := int64(int32(binary.LittleEndian.Uint32(data[at:])))
			switch r.Kind {
			case obj.Abs32:
				binary.LittleEndian.PutUint32(data[at:], uint32(target+old))
			case obj.Rel32:
				here := ImageBase + lay[i].rva + at + 4
				binary.LittleEndian.PutUint32(data[at:], uint32(target+old-here))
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
	le.PutUint16(out[p:], 0x14C) // i386
	le.PutUint16(out[p+2:], uint16(nsec))
	le.PutUint16(out[p+16:], 224)
	// EXECUTABLE_IMAGE | RELOCS_STRIPPED | LARGE_ADDRESS_AWARE | 32BIT_MACHINE
	le.PutUint16(out[p+18:], 0x0002|0x0001|0x0020|0x0100)
	p += 20
	// Optional Header (PE32)
	o := out[p:]
	le.PutUint16(o[0:], 0x10B)
	o[2] = 1 // Linker-Version 1.0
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
	le.PutUint32(o[4:], uint32(codeSize))
	le.PutUint32(o[8:], uint32(dataSize))
	le.PutUint32(o[16:], uint32(entry-ImageBase))
	le.PutUint32(o[20:], uint32(baseCode))
	le.PutUint32(o[24:], uint32(baseData))
	le.PutUint32(o[28:], ImageBase)
	le.PutUint32(o[32:], SectionAlign)
	le.PutUint32(o[36:], FileAlign)
	le.PutUint16(o[40:], 5) // Betriebssystem 5.0 (Windows 2000)
	le.PutUint16(o[48:], 5) // Subsystem-Version 5.0
	le.PutUint32(o[56:], uint32(imageSize))
	le.PutUint32(o[60:], uint32(headers))
	le.PutUint16(o[68:], opts.Subsystem)
	le.PutUint16(o[70:], 0x8000|0x0100) // TERMINAL_SERVER_AWARE | NX_COMPAT
	le.PutUint32(o[72:], opts.StackReserve)
	le.PutUint32(o[76:], 0x1000)
	le.PutUint32(o[80:], 0x100000)
	le.PutUint32(o[84:], 0x1000)
	le.PutUint32(o[92:], 16)
	dir := o[96:]
	le.PutUint32(dir[1*8:], dirImport[0])
	le.PutUint32(dir[1*8+4:], dirImport[1])
	le.PutUint32(dir[2*8:], dirRsrc[0])
	le.PutUint32(dir[2*8+4:], dirRsrc[1])
	le.PutUint32(dir[12*8:], dirIAT[0])
	le.PutUint32(dir[12*8+4:], dirIAT[1])
	p += 224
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

// importSize ist die Größe von .idata (siehe buildImports).
func importSize(imports []*obj.Import) int64 {
	data, _, _, _ := buildImports(imports, 0)
	return int64(len(data))
}

// buildImports legt den Inhalt von .idata an der Adresse base (RVA) an:
// zuerst alle Importadressentabellen (IAT) hintereinander, dann die
// Import-Deskriptoren, die Import-Lookup-Tabellen und die Namen. Es liefert
// die RVA jedes IAT-Eintrags und die Datenverzeichnisse Import und IAT.
func buildImports(imports []*obj.Import, base int64) ([]byte, map[*obj.Import]int64, [2]uint32, [2]uint32) {
	order, by := dlls(imports)
	le := binary.LittleEndian
	var iatSize int64
	for _, d := range order {
		iatSize += 4 * int64(len(by[d])+1)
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
			le.PutUint32(data[at:], uint32(base+hint[im]))        // IAT
			le.PutUint32(data[iltOff+at:], uint32(base+hint[im])) // ILT
			at += 4
		}
		at += 4 // Nullwort am Ende je Bibliothek
		desc := data[descOff+20*int64(i):]
		le.PutUint32(desc[0:], uint32(base+iltOff+iatStart)) // OriginalFirstThunk
		le.PutUint32(desc[12:], uint32(base+dllName[d]))     // Name
		le.PutUint32(desc[16:], uint32(base+iatStart))       // FirstThunk
	}
	return data, slot, [2]uint32{uint32(base + descOff), uint32(descSize)}, [2]uint32{uint32(base), uint32(iatSize)}
}
