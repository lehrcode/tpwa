// Package native bündelt die befehlssatzunabhängigen Bausteine der nativen
// Codegeneratoren x86 und amd64 (Etappe 36): Code-Puffer mit Marken, Fixups,
// Relaxation kurzer Sprünge und löschbaren Reserven, Blockreihenfolge mit
// Schleifenrotation sowie das Zählen von Temp-Zugriffen.
package native

import (
	"encoding/binary"
	"fmt"
)

// RelocKind unterscheidet Relocations im erzeugten Maschinencode.
type RelocKind uint8

// Arten von Relocations.
const (
	Abs32 RelocKind = iota // absolute 32-Bit-Adresse des Ziels
	Rel32                  // Ziel - (Stelle + 4)
	Abs64                  // absolute 64-Bit-Adresse des Ziels
)

// Reloc ist ein Verweis aus dem Code auf ein Symbol außerhalb (Import,
// Daten, TextSym), den erst das Dateiformat auflöst.
type Reloc struct {
	Off  int // Stelle der Adressbytes im Code
	Kind RelocKind
	Sym  string
}

// Label ist eine Sprungmarke im Code.
type Label int

type fixup struct {
	at    int // Stelle der 4 Bytes
	label Label
	abs   bool // Stelle der Marke im Code statt Abstand (mit Relocation TextSym)
}

// TextSym ist das Symbol der Relocations auf den Code selbst (Adressen von
// Marken, z. B. Routinen als prozedurale Werte); der Wert an der Stelle ist
// der Abstand ab dem Anfang des Codes.
const TextSym = "$text"

// Buf sammelt Maschinencode samt Marken, Fixups und Relocations.
//
// Mit Relax (Etappe 33) bekommen Jmp und Jcc einen 8-Bit-Abstand, wo er
// reicht, und Finish entfernt den nicht gebrauchten Teil reservierter
// Bereiche (Reserve/Keep); dabei verschiebt sich der Code. Alles, was auf
// eine Stelle im Code zeigt, muss deshalb über Marken, Fixups oder
// Relocations laufen; Byte-Positionen aus len(B) gelten nur bis Finish.
type Buf struct {
	B        []byte
	Relocs   []Reloc
	Relax    bool
	labels   []int // Offset je Marke, -1 solange offen
	fixups   []fixup
	jumps    []jumpSite
	reserves []reserved
}

// jumpSite ist ein Sprung, dessen Länge erst Finish festlegt.
type jumpSite struct {
	at    int  // Anfang des Befehls (lange Form im Puffer)
	cond  byte // Bedingung bei Jcc (0x0..0xF)
	isJcc bool
	label Label
	long  bool
}

func (j *jumpSite) oldLen() int {
	if j.isJcc {
		return 6
	}
	return 5
}

func (j *jumpSite) newLen() int {
	if j.long {
		return j.oldLen()
	}
	return 2
}

// reserved ist ein Bereich, von dem Finish nur die ersten keep Bytes
// behält.
type reserved struct {
	at, n, keep int
}

// NewLabel legt eine noch offene Marke an.
func (a *Buf) NewLabel() Label {
	a.labels = append(a.labels, -1)
	return Label(len(a.labels) - 1)
}

// Bind setzt die Marke auf die aktuelle Stelle.
func (a *Buf) Bind(l Label) {
	if a.labels[l] >= 0 {
		panic("native: Marke doppelt gesetzt")
	}
	a.labels[l] = len(a.B)
}

// Offset liefert die Stelle einer gesetzten Marke.
func (a *Buf) Offset(l Label) int { return a.labels[l] }

// Reserve hält n Bytes frei (mit nop gefüllt) und liefert ihre Nummer für
// Keep und ReserveAt. Ohne Relax bleiben alle n Bytes stehen.
func (a *Buf) Reserve(n int) int {
	a.reserves = append(a.reserves, reserved{at: len(a.B), n: n, keep: n})
	for range n {
		a.B = append(a.B, 0x90)
	}
	return len(a.reserves) - 1
}

// ReserveAt liefert die Stelle des reservierten Bereichs r (bis Finish).
func (a *Buf) ReserveAt(r int) int { return a.reserves[r].at }

// Keep legt fest, dass von Bereich r nur die ersten k Bytes bleiben (mit
// Relax; sonst bleibt der Rest als nop stehen).
func (a *Buf) Keep(r, k int) {
	if a.Relax {
		a.reserves[r].keep = k
	}
}

// FillReserve schreibt in den reservierten Bereich r die lange Form (ohne
// Relax) oder die kurze, von der Finish den Rest entfernt.
func (a *Buf) FillReserve(r int, long, short []byte) {
	at := a.ReserveAt(r)
	if a.Relax {
		copy(a.B[at:], short)
		a.Keep(r, len(short))
		return
	}
	copy(a.B[at:], long)
}

// Emit hängt Bytes an den Puffer an.
func (a *Buf) Emit(b ...byte) { a.B = append(a.B, b...) }

// Imm16 hängt eine 16-Bit-Konstante (Little Endian) an.
func (a *Buf) Imm16(v uint16) { a.B = binary.LittleEndian.AppendUint16(a.B, v) }

// Imm32 hängt eine 32-Bit-Konstante (Little Endian) an.
func (a *Buf) Imm32(v int32) { a.B = binary.LittleEndian.AppendUint32(a.B, uint32(v)) }

// Imm64 hängt eine 64-Bit-Konstante (Little Endian) an.
func (a *Buf) Imm64(v int64) { a.B = binary.LittleEndian.AppendUint64(a.B, uint64(v)) }

// AddReloc vermerkt eine Relocation an der Stelle off.
func (a *Buf) AddReloc(off int, kind RelocKind, sym string) {
	a.Relocs = append(a.Relocs, Reloc{Off: off, Kind: kind, Sym: sym})
}

// Rel32 schreibt 4 Platzhalter-Bytes für einen relativen 32-Bit-Abstand zu l
// (Ziel - (Stelle + 4)).
func (a *Buf) Rel32(l Label) {
	a.fixups = append(a.fixups, fixup{at: len(a.B), label: l})
	a.Imm32(0)
}

// LabelAbs32 schreibt die absolute 32-Bit-Adresse der Marke l (Relocation
// TextSym).
func (a *Buf) LabelAbs32(l Label) {
	at := len(a.B)
	a.fixups = append(a.fixups, fixup{at: at, label: l, abs: true})
	a.Relocs = append(a.Relocs, Reloc{Off: at, Kind: Abs32, Sym: TextSym})
	a.Imm32(0)
}

// Jmp ist jmp zur Marke (rel32, mit Relax wenn möglich rel8).
func (a *Buf) Jmp(l Label) {
	if a.Relax {
		a.jumps = append(a.jumps, jumpSite{at: len(a.B), label: l})
		a.Emit(0xE9, 0, 0, 0, 0)
		return
	}
	a.Emit(0xE9)
	a.Rel32(l)
}

// JccByte ist jcc mit Bedingungscode cond (0x0..0xF) zur Marke (rel32, mit
// Relax wenn möglich rel8).
func (a *Buf) JccByte(cond byte, l Label) {
	if a.Relax {
		a.jumps = append(a.jumps, jumpSite{at: len(a.B), cond: cond, isJcc: true, label: l})
		a.Emit(0x0F, 0x80+cond, 0, 0, 0, 0)
		return
	}
	a.Emit(0x0F, 0x80+cond)
	a.Rel32(l)
}

// PatchJmp schreibt an die Stelle at (5 freigehaltene Bytes) jmp rel32 zur
// Marke.
func (a *Buf) PatchJmp(at int, l Label) {
	a.B[at] = 0xE9
	a.fixups = append(a.fixups, fixup{at: at + 1, label: l})
}

// Finish setzt die Abstände aller Sprünge auf Marken ein; mit Relax wählt
// es zuvor die kürzesten Sprünge und kürzt reservierte Bereiche.
func (a *Buf) Finish() error {
	if a.Relax {
		if err := a.relax(); err != nil {
			return err
		}
	}
	for _, f := range a.fixups {
		to := a.labels[f.label]
		if to < 0 {
			return fmt.Errorf("native: Marke %d nicht gesetzt", f.label)
		}
		if f.abs {
			binary.LittleEndian.PutUint32(a.B[f.at:], uint32(to))
			continue
		}
		binary.LittleEndian.PutUint32(a.B[f.at:], uint32(int32(to-(f.at+4))))
	}
	a.fixups = nil
	return nil
}
