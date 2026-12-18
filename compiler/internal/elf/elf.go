// Package elf schreibt aus einem obj.File ein statisches ELF-Programm für
// Linux (Etappe 55): ET_EXEC an der festen Basis 0x400000 ohne
// Relocations, ohne PT_INTERP und ohne dynamische Bibliotheken. Die erste
// Seite trägt die Köpfe (lesbar), danach folgen die Abschnitte des
// obj.File in ihrer Reihenfolge, jeder ab einer neuen Seite und mit einem
// eigenen PT_LOAD (Code R+X, Konstanten R, Daten samt BSS R+W). Dazu
// PT_GNU_STACK ohne X und Abschnittsköpfe (.data/.bss, .text, .rodata,
// .symtab, .strtab, .shstrtab), damit objdump, gdb und perf die Datei
// verstehen. ELF32 (i386) und ELF64 (x86-64) gehen gleich.
package elf

import (
	"encoding/binary"
	"fmt"

	"github.com/lehrcode/tpwa/compiler/internal/obj"
)

// Feste Werte des Layouts.
const (
	Base     = 0x400000
	PageSize = 0x1000
	// FirstSectionVA ist die Adresse des ersten Abschnitts (hinter der
	// Seite mit den Köpfen); dort liegt das Datensegment der IR
	// (ir.Options.DataBase).
	FirstSectionVA = Base + PageSize
)

// Options steuert die Ausgabe.
type Options struct {
	// Class64 erzeugt ELF64 für x86-64 (linux64), sonst ELF32 für i386.
	Class64 bool
}

// Werte aus der ELF-Spezifikation.
const (
	etExec      = 2
	emX86_64    = 62
	em386       = 3
	ptLoad      = 1
	ptGNUStack  = 0x6474e551
	pfX         = 1
	pfW         = 2
	pfR         = 4
	shtProgbits = 1
	shtSymtab   = 2
	shtStrtab   = 3
	shtNobits   = 8
	shfWrite    = 1
	shfAlloc    = 2
	shfExec     = 4
	sttFunc     = 2
	stbGlobal   = 1
)

func align(v, a int64) int64 { return (v + a - 1) / a * a }

// seg ist ein Abschnitt des obj.File mit seiner Lage.
type seg struct {
	sec  *obj.Section
	data []byte // Inhalt mit aufgelösten Relocations
	va   int64
	off  int64 // Lage in der Datei
}

// Write erzeugt das ELF-Programm.
func Write(f *obj.File, opts Options) ([]byte, error) {
	w := &writer{c64: opts.Class64}
	segs := make([]seg, len(f.Sections))
	va := int64(FirstSectionVA)
	for i, s := range f.Sections {
		segs[i] = seg{sec: s, va: va}
		va = align(va+max(s.Size(), 1), PageSize)
	}
	addr := func(r obj.Ref) (int64, error) {
		if r.Import != nil {
			return 0, fmt.Errorf("elf: Import %s!%s unter Linux", r.Import.DLL, r.Import.Name)
		}
		for _, s := range segs {
			if s.sec == r.Sec {
				return s.va + r.Off, nil
			}
		}
		return 0, fmt.Errorf("elf: Abschnitt eines Ziels fehlt")
	}
	le := binary.LittleEndian
	for i := range segs {
		s := segs[i].sec
		data := append([]byte{}, s.Data...)
		for _, r := range s.Relocs {
			target, err := addr(r.Target)
			if err != nil {
				return nil, err
			}
			at := r.Off
			switch r.Kind {
			case obj.Abs32:
				v := target + int64(int32(le.Uint32(data[at:])))
				if opts.Class64 && (v < 0 || v > 0x7FFFFFFF) {
					// x86-64 erweitert disp32/imm32 mit Vorzeichen
					return nil, fmt.Errorf("elf: absolute 32-Bit-Adresse %#x über 2 GB", v)
				}
				le.PutUint32(data[at:], uint32(v))
			case obj.Rel32:
				here := segs[i].va + at + 4
				le.PutUint32(data[at:], uint32(target+int64(int32(le.Uint32(data[at:])))-here))
			case obj.Abs64:
				le.PutUint64(data[at:], uint64(target+int64(le.Uint64(data[at:]))))
			default:
				return nil, fmt.Errorf("elf: Relocation %d unter Linux", r.Kind)
			}
		}
		segs[i].data = data
	}
	entry, err := addr(f.Entry)
	if err != nil {
		return nil, err
	}

	// Lage in der Datei: Köpfe in der ersten Seite, jeder Abschnitt ab
	// einer neuen Seite (Versatz ≡ Adresse modulo Seitengröße)
	off := int64(PageSize)
	for i := range segs {
		segs[i].off = off
		off = align(off+int64(len(segs[i].data)), PageSize)
	}
	w.out = make([]byte, off)
	for _, s := range segs {
		copy(w.out[s.off:], s.data)
	}

	// Symbole, Namen der Abschnitte, Abschnittsköpfe hinter den Inhalten
	shstr := newStrtab()
	type shdr struct {
		name                   uint32
		typ                    uint32
		flags, addr, off, size int64
		link, info             uint32
		addralign, entsize     int64
	}
	shdrs := []shdr{{}}
	index := map[*obj.Section]int{}
	for _, s := range segs {
		name, flags, typ := s.sec.Name, int64(shfAlloc), uint32(shtProgbits)
		switch {
		case s.sec.Exec:
			flags |= shfExec
		case s.sec.Write:
			flags |= shfWrite
		}
		if name == ".rdata" {
			name = ".rodata"
		}
		index[s.sec] = len(shdrs)
		shdrs = append(shdrs, shdr{name: shstr.add(name), typ: typ, flags: flags, addr: s.va, off: s.off,
			size: int64(len(s.data)), addralign: 16})
		if s.sec.BSS > 0 {
			shdrs = append(shdrs, shdr{name: shstr.add(".bss"), typ: shtNobits, flags: shfAlloc | shfWrite,
				addr: s.va + int64(len(s.data)), off: s.off + int64(len(s.data)), size: s.sec.BSS, addralign: 16})
		}
	}
	strtab := newStrtab()
	var symtab []byte
	symSize := int64(16)
	if w.c64 {
		symSize = 24
	}
	symtab = append(symtab, make([]byte, symSize)...) // Eintrag 0
	for _, sym := range f.Symbols {
		a, err := addr(obj.Ref{Sec: sym.Sec, Off: sym.Off})
		if err != nil {
			return nil, err
		}
		name, info, shndx := strtab.add(sym.Name), byte(stbGlobal<<4|sttFunc), uint16(index[sym.Sec])
		if w.c64 {
			symtab = le.AppendUint32(symtab, name)
			symtab = append(symtab, info, 0)
			symtab = le.AppendUint16(symtab, shndx)
			symtab = le.AppendUint64(symtab, uint64(a))
			symtab = le.AppendUint64(symtab, uint64(sym.Size))
		} else {
			symtab = le.AppendUint32(symtab, name)
			symtab = le.AppendUint32(symtab, uint32(a))
			symtab = le.AppendUint32(symtab, uint32(sym.Size))
			symtab = append(symtab, info, 0)
			symtab = le.AppendUint16(symtab, shndx)
		}
	}
	put := func(b []byte, al int64) int64 {
		for int64(len(w.out))%al != 0 {
			w.out = append(w.out, 0)
		}
		at := int64(len(w.out))
		w.out = append(w.out, b...)
		return at
	}
	symName, strName, shstrName := shstr.add(".symtab"), shstr.add(".strtab"), shstr.add(".shstrtab")
	symOff := put(symtab, 8)
	strIdx := uint32(len(shdrs) + 1)
	shdrs = append(shdrs, shdr{name: symName, typ: shtSymtab, off: symOff, size: int64(len(symtab)),
		link: strIdx, info: 1, addralign: 8, entsize: symSize})
	shdrs = append(shdrs, shdr{name: strName, typ: shtStrtab, off: put(strtab.b, 1), size: int64(len(strtab.b)), addralign: 1})
	shstrIdx := len(shdrs)
	shdrs = append(shdrs, shdr{name: shstrName, typ: shtStrtab, off: put(shstr.b, 1), size: int64(len(shstr.b)), addralign: 1})
	shoff := int64(len(w.out))
	for int64(len(w.out))%8 != 0 {
		w.out = append(w.out, 0)
		shoff = int64(len(w.out))
	}
	for _, h := range shdrs {
		if w.c64 {
			w.out = le.AppendUint32(w.out, h.name)
			w.out = le.AppendUint32(w.out, h.typ)
			w.out = le.AppendUint64(w.out, uint64(h.flags))
			w.out = le.AppendUint64(w.out, uint64(h.addr))
			w.out = le.AppendUint64(w.out, uint64(h.off))
			w.out = le.AppendUint64(w.out, uint64(h.size))
			w.out = le.AppendUint32(w.out, h.link)
			w.out = le.AppendUint32(w.out, h.info)
			w.out = le.AppendUint64(w.out, uint64(h.addralign))
			w.out = le.AppendUint64(w.out, uint64(h.entsize))
		} else {
			for _, v := range []uint32{h.name, h.typ, uint32(h.flags), uint32(h.addr), uint32(h.off), uint32(h.size),
				h.link, h.info, uint32(h.addralign), uint32(h.entsize)} {
				w.out = le.AppendUint32(w.out, v)
			}
		}
	}

	// Programmköpfe: Köpfe, je Abschnitt ein PT_LOAD, PT_GNU_STACK
	type phdr struct {
		typ, flags                 uint32
		off, va, filesz, memsz, al int64
	}
	ehSize, phSize, shSize := int64(52), int64(32), int64(40)
	if w.c64 {
		ehSize, phSize, shSize = 64, 56, 64
	}
	nph := int64(len(segs) + 2)
	headers := ehSize + phSize*nph
	if headers > PageSize {
		return nil, fmt.Errorf("elf: zu viele Abschnitte")
	}
	phdrs := []phdr{{typ: ptLoad, flags: pfR, off: 0, va: Base, filesz: headers, memsz: headers, al: PageSize}}
	for _, s := range segs {
		flags := uint32(pfR)
		switch {
		case s.sec.Exec:
			flags |= pfX
		case s.sec.Write:
			flags |= pfW
		}
		phdrs = append(phdrs, phdr{typ: ptLoad, flags: flags, off: s.off, va: s.va,
			filesz: int64(len(s.data)), memsz: s.sec.Size(), al: PageSize})
	}
	phdrs = append(phdrs, phdr{typ: ptGNUStack, flags: pfR | pfW, al: 16})

	// ELF-Kopf
	h := w.out[:0:0]
	h = append(h, 0x7F, 'E', 'L', 'F')
	if w.c64 {
		h = append(h, 2) // ELFCLASS64
	} else {
		h = append(h, 1) // ELFCLASS32
	}
	h = append(h, 1, 1, 0) // little endian, Version 1, System V
	h = append(h, make([]byte, 8)...)
	h = le.AppendUint16(h, etExec)
	if w.c64 {
		h = le.AppendUint16(h, emX86_64)
	} else {
		h = le.AppendUint16(h, em386)
	}
	h = le.AppendUint32(h, 1)
	if w.c64 {
		h = le.AppendUint64(h, uint64(entry))
		h = le.AppendUint64(h, uint64(ehSize))
		h = le.AppendUint64(h, uint64(shoff))
	} else {
		h = le.AppendUint32(h, uint32(entry))
		h = le.AppendUint32(h, uint32(ehSize))
		h = le.AppendUint32(h, uint32(shoff))
	}
	h = le.AppendUint32(h, 0) // e_flags
	h = le.AppendUint16(h, uint16(ehSize))
	h = le.AppendUint16(h, uint16(phSize))
	h = le.AppendUint16(h, uint16(nph))
	h = le.AppendUint16(h, uint16(shSize))
	h = le.AppendUint16(h, uint16(len(shdrs)))
	h = le.AppendUint16(h, uint16(shstrIdx))
	for _, p := range phdrs {
		if w.c64 {
			h = le.AppendUint32(h, p.typ)
			h = le.AppendUint32(h, p.flags)
			h = le.AppendUint64(h, uint64(p.off))
			h = le.AppendUint64(h, uint64(p.va))
			h = le.AppendUint64(h, uint64(p.va))
			h = le.AppendUint64(h, uint64(p.filesz))
			h = le.AppendUint64(h, uint64(p.memsz))
			h = le.AppendUint64(h, uint64(p.al))
		} else {
			for _, v := range []uint32{p.typ, uint32(p.off), uint32(p.va), uint32(p.va), uint32(p.filesz),
				uint32(p.memsz), p.flags, uint32(p.al)} {
				h = le.AppendUint32(h, v)
			}
		}
	}
	copy(w.out, h)
	return w.out, nil
}

type writer struct {
	c64 bool
	out []byte
}

// strtab ist eine String-Tabelle (beginnt mit einem Null-Byte).
type strtab struct {
	b   []byte
	idx map[string]uint32
}

func newStrtab() *strtab { return &strtab{b: []byte{0}, idx: map[string]uint32{}} }

func (t *strtab) add(s string) uint32 {
	if s == "" {
		return 0
	}
	if i, ok := t.idx[s]; ok {
		return i
	}
	i := uint32(len(t.b))
	t.b = append(append(t.b, s...), 0)
	t.idx[s] = i
	return i
}
