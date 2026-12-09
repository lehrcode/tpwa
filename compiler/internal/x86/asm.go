// Package x86 erzeugt 32-Bit-x86-Maschinencode aus der IR (Ziel win32,
// Etappen 23 und 24): einen Encoder für die benutzten Befehle (asm.go) und
// den Codegenerator (gen.go, vstack.go, expr.go, instr.go, runtime.go).
// Er kennt kein Dateiformat; das Ergebnis ist ein neutrales obj.File, das
// das Paket pe als .exe schreibt.
package x86

import (
	"encoding/binary"
	"fmt"
)

// Reg ist ein 32-Bit-Register (bei Byte-Befehlen AL, CL, DL, BL).
type Reg uint8

// Register in der Kodierung von x86.
const (
	EAX Reg = iota
	ECX
	EDX
	EBX
	ESP
	EBP
	ESI
	EDI
)

var regNames = [...]string{"eax", "ecx", "edx", "ebx", "esp", "ebp", "esi", "edi"}

func (r Reg) String() string { return regNames[r] }

// Mem ist ein Speicheroperand [Base+Disp] oder, ohne Base, [Disp] (absolute
// Adresse), mit Scale ≠ 0 zusätzlich Index*Scale (SIB, Etappe 33; Index
// nicht ESP). Mit Sym ist Disp relativ zu einem Symbol, das erst das
// Dateiformat auflöst (Relocation, z. B. Konstanten in .rdata).
type Mem struct {
	Base    Reg
	HasBase bool
	Index   Reg
	Scale   uint8 // 0 (kein Index), 1, 2, 4 oder 8
	Disp    int32
	Sym     string
}

// At ist [r+disp].
func At(r Reg, disp int32) Mem { return Mem{Base: r, HasBase: true, Disp: disp} }

// Abs ist [addr].
func Abs(addr int32) Mem { return Mem{Disp: addr} }

// SymAt ist [sym+disp].
func SymAt(sym string, disp int32) Mem { return Mem{Disp: disp, Sym: sym} }

// WithIndex liefert den Operanden mit Index r*scale (1, 2, 4 oder 8).
func (m Mem) WithIndex(r Reg, scale uint8) Mem {
	if r == ESP || scale == 0 || scale&(scale-1) != 0 || scale > 8 {
		panic("x86: ungültiger Index")
	}
	m.Index, m.Scale = r, scale
	return m
}

// Off liefert den Operanden um d Byte verschoben.
func (m Mem) Off(d int32) Mem { m.Disp += d; return m }

// Cond ist eine Bedingung für Jcc und SETcc.
type Cond uint8

// Bedingungen in der Kodierung von x86.
const (
	CondO  Cond = 0x0
	CondNO Cond = 0x1
	CondB  Cond = 0x2 // unter (ohne Vorzeichen)
	CondAE Cond = 0x3
	CondE  Cond = 0x4
	CondNE Cond = 0x5
	CondBE Cond = 0x6
	CondA  Cond = 0x7
	CondS  Cond = 0x8
	CondNS Cond = 0x9
	CondP  Cond = 0xA // Parität (ucomisd: ungeordnet, NaN)
	CondNP Cond = 0xB
	CondL  Cond = 0xC // kleiner (mit Vorzeichen)
	CondGE Cond = 0xD
	CondLE Cond = 0xE
	CondG  Cond = 0xF
)

// Alu ist eine zweistellige Rechenoperation der Gruppe 1.
type Alu uint8

// Operationen der Gruppe 1 (Wert = /digit).
const (
	ADD Alu = 0
	OR  Alu = 1
	ADC Alu = 2
	SBB Alu = 3
	AND Alu = 4
	SUB Alu = 5
	XOR Alu = 6
	CMP Alu = 7
)

// Shift ist eine Schiebeoperation der Gruppe 2.
type Shift uint8

// Schiebeoperationen (Wert = /digit).
const (
	RCL Shift = 2
	SHL Shift = 4
	SHR Shift = 5
	SAR Shift = 7
)

// RelocKind unterscheidet Relocations.
type RelocKind uint8

// Arten von Relocations.
const (
	Abs32 RelocKind = iota // absolute Adresse des Ziels
	Rel32                  // Ziel - (Stelle + 4)
)

// Reloc ist ein Verweis aus dem Code auf ein Symbol außerhalb (Import,
// Daten), den erst das Dateiformat auflöst.
type Reloc struct {
	Off  int // Stelle der 4 Bytes im Code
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

// Asm sammelt Maschinencode.
//
// Mit Relax (Etappe 33) bekommen Jmp und Jcc einen 8-Bit-Abstand, wo er
// reicht, und Finish entfernt den nicht gebrauchten Teil reservierter
// Bereiche (Reserve/Keep); dabei verschiebt sich der Code. Alles, was auf
// eine Stelle im Code zeigt, muss deshalb über Marken, Fixups oder
// Relocations laufen; Byte-Positionen aus len(B) gelten nur bis Finish.
type Asm struct {
	B      []byte
	Relocs []Reloc
	labels []int // Offset je Marke, -1 solange offen
	fixups []fixup
	// Relax: kurze Sprünge und Kürzen reservierter Bereiche in Finish
	Relax    bool
	jumps    []jumpSite
	reserves []reserved
}

// jumpSite ist ein Sprung, dessen Länge erst Finish festlegt.
type jumpSite struct {
	at    int  // Anfang des Befehls (lange Form im Puffer)
	cond  Cond // Bedingung bei Jcc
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
func (a *Asm) NewLabel() Label {
	a.labels = append(a.labels, -1)
	return Label(len(a.labels) - 1)
}

// Bind setzt die Marke auf die aktuelle Stelle.
func (a *Asm) Bind(l Label) {
	if a.labels[l] >= 0 {
		panic("x86: Marke doppelt gesetzt")
	}
	a.labels[l] = len(a.B)
}

// Offset liefert die Stelle einer gesetzten Marke.
func (a *Asm) Offset(l Label) int { return a.labels[l] }

// Reserve hält n Bytes frei (mit nop gefüllt) und liefert ihre Nummer für
// Keep und ReserveAt. Ohne Relax bleiben alle n Bytes stehen.
func (a *Asm) Reserve(n int) int {
	a.reserves = append(a.reserves, reserved{at: len(a.B), n: n, keep: n})
	for i := 0; i < n; i++ {
		a.B = append(a.B, 0x90)
	}
	return len(a.reserves) - 1
}

// ReserveAt liefert die Stelle des reservierten Bereichs r (bis Finish).
func (a *Asm) ReserveAt(r int) int { return a.reserves[r].at }

// Keep legt fest, dass von Bereich r nur die ersten k Bytes bleiben (mit
// Relax; sonst bleibt der Rest als nop stehen).
func (a *Asm) Keep(r, k int) {
	if a.Relax {
		a.reserves[r].keep = k
	}
}

// Finish setzt die Abstände aller Sprünge auf Marken ein; mit Relax wählt
// es zuvor die kürzesten Sprünge und kürzt reservierte Bereiche.
func (a *Asm) Finish() error {
	if a.Relax {
		if err := a.relax(); err != nil {
			return err
		}
	}
	for _, f := range a.fixups {
		to := a.labels[f.label]
		if to < 0 {
			return fmt.Errorf("x86: Marke %d nicht gesetzt", f.label)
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

func (a *Asm) byte1(b ...byte) { a.B = append(a.B, b...) }

func (a *Asm) imm32(v int32) { a.B = binary.LittleEndian.AppendUint32(a.B, uint32(v)) }

func (a *Asm) imm16(v uint16) { a.B = binary.LittleEndian.AppendUint16(a.B, v) }

func fitsInt8(v int32) bool { return v >= -128 && v <= 127 }

// modrm schreibt ModRM (und SIB, Displacement) für einen Speicheroperand;
// reg ist das Registerfeld bzw. /digit. Es liefert die Stelle eines
// 32-Bit-Displacements (für Relocations) oder -1.
func (a *Asm) modrm(reg byte, m Mem) int {
	var ss byte
	if m.Scale != 0 {
		ss = map[uint8]byte{1: 0, 2: 1, 4: 2, 8: 3}[m.Scale]
	}
	if !m.HasBase {
		if m.Scale != 0 {
			a.byte1(0x04|reg<<3, ss<<6|byte(m.Index)<<3|5) // [index*s+disp32]
		} else {
			a.byte1(0x05 | reg<<3) // mod 00, rm 101: [disp32]
		}
		at := len(a.B)
		a.imm32(m.Disp)
		a.symReloc(at, m)
		return at
	}
	base := byte(m.Base)
	var mod byte
	switch {
	case m.Sym != "":
		mod = 2
	case m.Disp == 0 && m.Base != EBP:
		mod = 0
	case fitsInt8(m.Disp):
		mod = 1
	default:
		mod = 2
	}
	switch {
	case m.Scale != 0:
		a.byte1(mod<<6|reg<<3|4, ss<<6|byte(m.Index)<<3|base)
	case m.Base == ESP:
		a.byte1(mod<<6|reg<<3|base, 0x24) // SIB: Basis ESP, kein Index
	default:
		a.byte1(mod<<6 | reg<<3 | base)
	}
	switch mod {
	case 1:
		a.byte1(byte(int8(m.Disp)))
	case 2:
		at := len(a.B)
		a.imm32(m.Disp)
		a.symReloc(at, m)
		return at
	}
	return -1
}

func (a *Asm) symReloc(at int, m Mem) {
	if m.Sym != "" {
		a.Relocs = append(a.Relocs, Reloc{Off: at, Kind: Abs32, Sym: m.Sym})
	}
}

// modrmReg schreibt ModRM für zwei Register (mod 11).
func (a *Asm) modrmReg(reg, rm byte) { a.byte1(0xC0 | reg<<3 | rm) }

// ---------------------------------------------------------------------------
// Datentransport

// MovRI ist mov r, imm32.
func (a *Asm) MovRI(r Reg, v int32) {
	a.byte1(0xB8 + byte(r))
	a.imm32(v)
}

// MovRR ist mov dst, src.
func (a *Asm) MovRR(dst, src Reg) {
	a.byte1(0x89)
	a.modrmReg(byte(src), byte(dst))
}

// Load ist mov r, dword [m].
func (a *Asm) Load(r Reg, m Mem) {
	a.byte1(0x8B)
	a.modrm(byte(r), m)
}

// Store ist mov dword [m], r.
func (a *Asm) Store(m Mem, r Reg) {
	a.byte1(0x89)
	a.modrm(byte(r), m)
}

// Store16 ist mov word [m], r16.
func (a *Asm) Store16(m Mem, r Reg) {
	a.byte1(0x66, 0x89)
	a.modrm(byte(r), m)
}

// Store8 ist mov byte [m], r8 (nur EAX bis EBX).
func (a *Asm) Store8(m Mem, r Reg) {
	if r > EBX {
		panic("x86: Byte-Register nur AL bis BL")
	}
	a.byte1(0x88)
	a.modrm(byte(r), m)
}

// StoreI ist mov dword [m], imm32.
func (a *Asm) StoreI(m Mem, v int32) {
	a.byte1(0xC7)
	a.modrm(0, m)
	a.imm32(v)
}

// StoreI8 ist mov byte [m], imm8.
func (a *Asm) StoreI8(m Mem, v int8) {
	a.byte1(0xC6)
	a.modrm(0, m)
	a.byte1(byte(v))
}

// StoreI16 ist mov word [m], imm16.
func (a *Asm) StoreI16(m Mem, v int16) {
	a.byte1(0x66, 0xC7)
	a.modrm(0, m)
	a.imm16(uint16(v))
}

// Movzx8 ist movzx r, byte [m]; Movsx8, Movzx16, Movsx16 entsprechend.
func (a *Asm) Movzx8(r Reg, m Mem) { a.byte1(0x0F, 0xB6); a.modrm(byte(r), m) }

// Movsx8 ist movsx r, byte [m].
func (a *Asm) Movsx8(r Reg, m Mem) { a.byte1(0x0F, 0xBE); a.modrm(byte(r), m) }

// Movzx16 ist movzx r, word [m].
func (a *Asm) Movzx16(r Reg, m Mem) { a.byte1(0x0F, 0xB7); a.modrm(byte(r), m) }

// Movsx16 ist movsx r, word [m].
func (a *Asm) Movsx16(r Reg, m Mem) { a.byte1(0x0F, 0xBF); a.modrm(byte(r), m) }

// MovzxRR8 ist movzx dst, src8 (src AL bis BL).
func (a *Asm) MovzxRR8(dst, src Reg) { a.byte1(0x0F, 0xB6); a.modrmReg(byte(dst), byte(src)) }

// MovsxRR8 ist movsx dst, src8 (src AL bis BL).
func (a *Asm) MovsxRR8(dst, src Reg) { a.byte1(0x0F, 0xBE); a.modrmReg(byte(dst), byte(src)) }

// MovsxRR16 ist movsx dst, src16.
func (a *Asm) MovsxRR16(dst, src Reg) { a.byte1(0x0F, 0xBF); a.modrmReg(byte(dst), byte(src)) }

// Lea ist lea r, [m].
func (a *Asm) Lea(r Reg, m Mem) {
	a.byte1(0x8D)
	a.modrm(byte(r), m)
}

// PushR ist push r.
func (a *Asm) PushR(r Reg) { a.byte1(0x50 + byte(r)) }

// PopR ist pop r.
func (a *Asm) PopR(r Reg) { a.byte1(0x58 + byte(r)) }

// PushM ist push dword [m].
func (a *Asm) PushM(m Mem) { a.byte1(0xFF); a.modrm(6, m) }

// PushI ist push imm (imm8 mit Vorzeichen, sonst imm32).
func (a *Asm) PushI(v int32) {
	if fitsInt8(v) {
		a.byte1(0x6A, byte(int8(v)))
		return
	}
	a.byte1(0x68)
	a.imm32(v)
}

// ---------------------------------------------------------------------------
// Rechnen

// AluRR ist op dst, src (add, or, and, sub, xor, cmp).
func (a *Asm) AluRR(op Alu, dst, src Reg) {
	a.byte1(byte(op)<<3 | 0x01)
	a.modrmReg(byte(src), byte(dst))
}

// AluRI ist op r, imm (imm8 mit Vorzeichen, sonst imm32).
func (a *Asm) AluRI(op Alu, r Reg, v int32) {
	if fitsInt8(v) {
		a.byte1(0x83)
		a.modrmReg(byte(op), byte(r))
		a.byte1(byte(int8(v)))
		return
	}
	a.byte1(0x81)
	a.modrmReg(byte(op), byte(r))
	a.imm32(v)
}

// AluMI ist op [m], imm mit size Byte (1, 2 oder 4); imm8 mit Vorzeichen,
// wo es passt.
func (a *Asm) AluMI(op Alu, m Mem, v int32, size int) {
	switch size {
	case 1:
		a.byte1(0x80)
		a.modrm(byte(op), m)
		a.byte1(byte(v))
		return
	case 2:
		a.byte1(0x66)
		v = int32(int16(v))
	}
	if fitsInt8(v) {
		a.byte1(0x83)
		a.modrm(byte(op), m)
		a.byte1(byte(int8(v)))
		return
	}
	a.byte1(0x81)
	a.modrm(byte(op), m)
	if size == 2 {
		a.imm16(uint16(v))
	} else {
		a.imm32(v)
	}
}

// AluMR ist op [m], r mit size Byte (1: r ist AL bis BL).
func (a *Asm) AluMR(op Alu, m Mem, r Reg, size int) {
	switch size {
	case 1:
		a.byte1(byte(op) << 3)
		a.modrm(byte(r), m)
		return
	case 2:
		a.byte1(0x66)
	}
	a.byte1(byte(op)<<3 | 0x01)
	a.modrm(byte(r), m)
}

// IncM ist inc [m] (dec mit dec) mit size Byte.
func (a *Asm) IncM(m Mem, size int, dec bool) {
	d := byte(0)
	if dec {
		d = 1
	}
	switch size {
	case 1:
		a.byte1(0xFE)
		a.modrm(d, m)
		return
	case 2:
		a.byte1(0x66)
	}
	a.byte1(0xFF)
	a.modrm(d, m)
}

// Imul ist imul dst, src.
func (a *Asm) Imul(dst, src Reg) { a.byte1(0x0F, 0xAF); a.modrmReg(byte(dst), byte(src)) }

// AluRM ist op r, dword [m].
func (a *Asm) AluRM(op Alu, r Reg, m Mem) { a.byte1(byte(op)<<3 | 0x03); a.modrm(byte(r), m) }

// ImulRM ist imul r, dword [m].
func (a *Asm) ImulRM(r Reg, m Mem) { a.byte1(0x0F, 0xAF); a.modrm(byte(r), m) }

// ImulRRI ist imul dst, src, imm.
func (a *Asm) ImulRRI(dst, src Reg, v int32) {
	if fitsInt8(v) {
		a.byte1(0x6B)
		a.modrmReg(byte(dst), byte(src))
		a.byte1(byte(int8(v)))
		return
	}
	a.byte1(0x69)
	a.modrmReg(byte(dst), byte(src))
	a.imm32(v)
}

// MulM ist mul dword [m] (edx:eax = eax * [m], ohne Vorzeichen).
func (a *Asm) MulM(m Mem) { a.byte1(0xF7); a.modrm(4, m) }

// Div ist div r (edx:eax / r ohne Vorzeichen).
func (a *Asm) Div(r Reg) { a.byte1(0xF7); a.modrmReg(6, byte(r)) }

// IncR ist inc r bzw. dec r.
func (a *Asm) IncR(r Reg, dec bool) {
	if dec {
		a.byte1(0x48 + byte(r))
	} else {
		a.byte1(0x40 + byte(r))
	}
}

// MulR ist mul r (edx:eax = eax * r ohne Vorzeichen).
func (a *Asm) MulR(r Reg) { a.byte1(0xF7); a.modrmReg(4, byte(r)) }

// ImulR ist imul r mit einem Operanden (edx:eax = eax * r mit Vorzeichen).
func (a *Asm) ImulR(r Reg) { a.byte1(0xF7); a.modrmReg(5, byte(r)) }

// IdivM ist idiv dword [m].
func (a *Asm) IdivM(m Mem) { a.byte1(0xF7); a.modrm(7, m) }

// ShiftRI ist shl/shr/sar/rcl r, n.
func (a *Asm) ShiftRI(op Shift, r Reg, n uint8) {
	if n == 1 {
		a.byte1(0xD1)
		a.modrmReg(byte(op), byte(r))
		return
	}
	a.byte1(0xC1)
	a.modrmReg(byte(op), byte(r))
	a.byte1(n)
}

// Shld ist shld dst, src, cl.
func (a *Asm) Shld(dst, src Reg) { a.byte1(0x0F, 0xA5); a.modrmReg(byte(src), byte(dst)) }

// Shrd ist shrd dst, src, cl.
func (a *Asm) Shrd(dst, src Reg) { a.byte1(0x0F, 0xAD); a.modrmReg(byte(src), byte(dst)) }

// ShldI ist shld dst, src, n.
func (a *Asm) ShldI(dst, src Reg, n uint8) {
	a.byte1(0x0F, 0xA4)
	a.modrmReg(byte(src), byte(dst))
	a.byte1(n)
}

// ShrdI ist shrd dst, src, n.
func (a *Asm) ShrdI(dst, src Reg, n uint8) {
	a.byte1(0x0F, 0xAC)
	a.modrmReg(byte(src), byte(dst))
	a.byte1(n)
}

// TestRI ist test r, imm32.
func (a *Asm) TestRI(r Reg, v int32) { a.byte1(0xF7); a.modrmReg(0, byte(r)); a.imm32(v) }

// TestMR ist test dword [m], r.
func (a *Asm) TestMR(m Mem, r Reg) { a.byte1(0x85); a.modrm(byte(r), m) }

// Cdq erweitert eax mit Vorzeichen nach edx:eax.
func (a *Asm) Cdq() { a.byte1(0x99) }

// Idiv ist idiv r (edx:eax / r, Quotient eax, Rest edx).
func (a *Asm) Idiv(r Reg) { a.byte1(0xF7); a.modrmReg(7, byte(r)) }

// Neg ist neg r.
func (a *Asm) Neg(r Reg) { a.byte1(0xF7); a.modrmReg(3, byte(r)) }

// Not ist not r.
func (a *Asm) Not(r Reg) { a.byte1(0xF7); a.modrmReg(2, byte(r)) }

// ShiftCL ist shl/shr/sar r, cl.
func (a *Asm) ShiftCL(op Shift, r Reg) { a.byte1(0xD3); a.modrmReg(byte(op), byte(r)) }

// Test ist test a, b.
func (a *Asm) Test(x, y Reg) { a.byte1(0x85); a.modrmReg(byte(y), byte(x)) }

// Setcc ist setcc r8 (AL bis BL).
func (a *Asm) Setcc(c Cond, r Reg) { a.byte1(0x0F, 0x90+byte(c)); a.modrmReg(0, byte(r)) }

// ---------------------------------------------------------------------------
// Sprünge und Aufrufe

func (a *Asm) rel32(l Label) {
	a.fixups = append(a.fixups, fixup{at: len(a.B), label: l})
	a.imm32(0)
}

// Jmp ist jmp zur Marke (rel32, mit Relax wenn möglich rel8).
func (a *Asm) Jmp(l Label) {
	if a.Relax {
		a.jumps = append(a.jumps, jumpSite{at: len(a.B), label: l})
		a.byte1(0xE9, 0, 0, 0, 0)
		return
	}
	a.byte1(0xE9)
	a.rel32(l)
}

// Jcc ist jcc zur Marke (rel32, mit Relax wenn möglich rel8).
func (a *Asm) Jcc(c Cond, l Label) {
	if a.Relax {
		a.jumps = append(a.jumps, jumpSite{at: len(a.B), cond: c, isJcc: true, label: l})
		a.byte1(0x0F, 0x80+byte(c), 0, 0, 0, 0)
		return
	}
	a.byte1(0x0F, 0x80+byte(c))
	a.rel32(l)
}

// Call ist call rel32 zur Marke.
func (a *Asm) Call(l Label) { a.byte1(0xE8); a.rel32(l) }

// CallR ist call r.
func (a *Asm) CallR(r Reg) { a.byte1(0xFF); a.modrmReg(2, byte(r)) }

// CallSym ist call dword [sym] (Import über die Importadressentabelle).
func (a *Asm) CallSym(sym string) { a.CallM(SymAt(sym, 0)) }

// JmpSym ist jmp dword [sym] (Sprungstelle zu einem Import).
func (a *Asm) JmpSym(sym string) { a.byte1(0xFF); a.modrm(4, SymAt(sym, 0)) }

// CallM ist call dword [m].
func (a *Asm) CallM(m Mem) { a.byte1(0xFF); a.modrm(2, m) }

// JmpR ist jmp r.
func (a *Asm) JmpR(r Reg) { a.byte1(0xFF); a.modrmReg(4, byte(r)) }

// PatchJmp schreibt an die Stelle at (5 freigehaltene Bytes) jmp rel32 zur
// Marke.
func (a *Asm) PatchJmp(at int, l Label) {
	a.B[at] = 0xE9
	a.fixups = append(a.fixups, fixup{at: at + 1, label: l})
}

// labelAbs schreibt die Adresse der Marke als imm32 (Relocation TextSym).
func (a *Asm) labelAbs(l Label) {
	at := len(a.B)
	a.fixups = append(a.fixups, fixup{at: at, label: l, abs: true})
	a.Relocs = append(a.Relocs, Reloc{Off: at, Kind: Abs32, Sym: TextSym})
	a.imm32(0)
}

// MovRLabel ist mov r, Adresse der Marke.
func (a *Asm) MovRLabel(r Reg, l Label) { a.byte1(0xB8 + byte(r)); a.labelAbs(l) }

// PushLabel ist push Adresse der Marke.
func (a *Asm) PushLabel(l Label) { a.byte1(0x68); a.labelAbs(l) }

// Ret ist ret bzw. ret n (Aufgerufener räumt n Byte Argumente ab).
func (a *Asm) Ret(n uint16) {
	if n == 0 {
		a.byte1(0xC3)
		return
	}
	a.byte1(0xC2)
	a.imm16(n)
}

// RepMovsb kopiert ecx Bytes von [esi] nach [edi].
func (a *Asm) RepMovsb() { a.byte1(0xF3, 0xA4) }

// RepStosb füllt ecx Bytes ab [edi] mit al.
func (a *Asm) RepStosb() { a.byte1(0xF3, 0xAA) }

// Cld löscht das Richtungsflag, Std setzt es.
func (a *Asm) Cld() { a.byte1(0xFC) }

// Std setzt das Richtungsflag.
func (a *Asm) Std() { a.byte1(0xFD) }

// Nop5 ist ein Leerbefehl mit 5 Byte (nopl [eax+eax*1+0]).
func (a *Asm) Nop5() { a.byte1(0x0F, 0x1F, 0x44, 0x00, 0x00) }

// Ud2 löst eine Ausnahme „ungültiger Befehl“ aus.
func (a *Asm) Ud2() { a.byte1(0x0F, 0x0B) }

// ---------------------------------------------------------------------------
// SSE2

// XReg ist ein SSE-Register.
type XReg uint8

// SSE-Register.
const (
	XMM0 XReg = iota
	XMM1
	XMM2
	XMM3
	XMM4
	XMM5
	XMM6
	XMM7
)

// SSE ist ein SSE-Befehl: Präfix (F2, F3, 66) und Opcode hinter 0F.
type SSE uint16

// SSE-Befehle. Mit „st“ die Richtung Register → Speicher.
const (
	MOVSD     SSE = 0xF210 // xmm ← xmm/m64
	MOVSDst   SSE = 0xF211 // m64 ← xmm
	MOVSS     SSE = 0xF310 // xmm ← m32
	MOVSSst   SSE = 0xF311 // m32 ← xmm
	SQRTSD    SSE = 0xF251
	ADDSD     SSE = 0xF258
	MULSD     SSE = 0xF259
	CVTSD2SS  SSE = 0xF25A
	CVTSS2SD  SSE = 0xF35A
	SUBSD     SSE = 0xF25C
	DIVSD     SSE = 0xF25E
	CVTSI2SD  SSE = 0xF22A // xmm ← r/m32
	CVTTSD2SI SSE = 0xF22C // r32 ← xmm/m64
	UCOMISD   SSE = 0x662E
	ANDPD     SSE = 0x6654
	XORPD     SSE = 0x6657
	MOVDQU    SSE = 0xF36F // xmm ← m128
	MOVDQUst  SSE = 0xF37F // m128 ← xmm
	PCMPEQB   SSE = 0x6674
	PMOVMSKB  SSE = 0x66D7 // r32 ← xmm
	PAND      SSE = 0x66DB
	PANDN     SSE = 0x66DF // xmm = (not xmm) and xmm/m128
	POR       SSE = 0x66EB
	PXOR      SSE = 0x66EF
)

// SseRR ist op reg, rm mit zwei Registern (je nach Befehl xmm oder r32).
func (a *Asm) SseRR(op SSE, reg, rm uint8) {
	a.byte1(byte(op>>8), 0x0F, byte(op))
	a.modrmReg(reg, rm)
}

// SseRM ist op reg, [m] bzw. op [m], reg.
func (a *Asm) SseRM(op SSE, reg uint8, m Mem) {
	a.byte1(byte(op>>8), 0x0F, byte(op))
	a.modrm(reg, m)
}

// ---------------------------------------------------------------------------
// x87 (nur für Umwandlungen zwischen Int64/Comp und Double und für
// Ergebnisse von Gleitkommafunktionen in ST0)

// X87 ist ein x87-Befehl mit Speicheroperand: Opcode und /digit.
type X87 uint16

// x87-Befehle.
const (
	FLD32   X87 = 0xD900
	FSTP32  X87 = 0xD903
	FLDCW   X87 = 0xD905
	FNSTCW  X87 = 0xD907
	FLD64   X87 = 0xDD00
	FSTP64  X87 = 0xDD03
	FADD32  X87 = 0xD800
	FILD64  X87 = 0xDF05
	FISTP64 X87 = 0xDF07
)

// X87M ist op [m].
func (a *Asm) X87M(op X87, m Mem) {
	a.byte1(byte(op >> 8))
	a.modrm(byte(op&7), m)
}

// FstpST0 verwirft ST0 (fstp st(0)).
func (a *Asm) FstpST0() { a.byte1(0xDD, 0xD8) }

// Frndint rundet ST0 nach dem Rundungsmodus.
func (a *Asm) Frndint() { a.byte1(0xD9, 0xFC) }
