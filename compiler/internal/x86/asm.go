// Package x86 erzeugt 32-Bit-x86-Maschinencode aus der IR (Ziel win32,
// Etappe 23): einen Encoder für die benutzten Befehle (asm.go) und den
// Codegenerator (gen.go). Er kennt kein Dateiformat; das Ergebnis ist ein
// neutrales obj.File, das das Paket pe als .exe schreibt.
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
// Adresse).
type Mem struct {
	Base    Reg
	HasBase bool
	Disp    int32
}

// At ist [r+disp].
func At(r Reg, disp int32) Mem { return Mem{Base: r, HasBase: true, Disp: disp} }

// Abs ist [addr].
func Abs(addr int32) Mem { return Mem{Disp: addr} }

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
	AND Alu = 4
	SUB Alu = 5
	XOR Alu = 6
	CMP Alu = 7
)

// Shift ist eine Schiebeoperation der Gruppe 2.
type Shift uint8

// Schiebeoperationen (Wert = /digit).
const (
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
}

// Asm sammelt Maschinencode.
type Asm struct {
	B      []byte
	Relocs []Reloc
	labels []int // Offset je Marke, -1 solange offen
	fixups []fixup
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

// Finish setzt die Abstände aller Sprünge auf Marken ein.
func (a *Asm) Finish() error {
	for _, f := range a.fixups {
		to := a.labels[f.label]
		if to < 0 {
			return fmt.Errorf("x86: Marke %d nicht gesetzt", f.label)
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
	if !m.HasBase {
		a.byte1(0x05 | reg<<3) // mod 00, rm 101: [disp32]
		at := len(a.B)
		a.imm32(m.Disp)
		return at
	}
	base := byte(m.Base)
	var mod byte
	switch {
	case m.Disp == 0 && m.Base != EBP:
		mod = 0
	case fitsInt8(m.Disp):
		mod = 1
	default:
		mod = 2
	}
	a.byte1(mod<<6 | reg<<3 | base)
	if m.Base == ESP {
		a.byte1(0x24) // SIB: Basis ESP, kein Index
	}
	switch mod {
	case 1:
		a.byte1(byte(int8(m.Disp)))
	case 2:
		at := len(a.B)
		a.imm32(m.Disp)
		return at
	}
	return -1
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

// Imul ist imul dst, src.
func (a *Asm) Imul(dst, src Reg) { a.byte1(0x0F, 0xAF); a.modrmReg(byte(dst), byte(src)) }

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

// Jmp ist jmp rel32 zur Marke.
func (a *Asm) Jmp(l Label) { a.byte1(0xE9); a.rel32(l) }

// Jcc ist jcc rel32 zur Marke.
func (a *Asm) Jcc(c Cond, l Label) { a.byte1(0x0F, 0x80+byte(c)); a.rel32(l) }

// Call ist call rel32 zur Marke.
func (a *Asm) Call(l Label) { a.byte1(0xE8); a.rel32(l) }

// CallR ist call r.
func (a *Asm) CallR(r Reg) { a.byte1(0xFF); a.modrmReg(2, byte(r)) }

// CallSym ist call dword [sym] (Import über die Importadressentabelle).
func (a *Asm) CallSym(sym string) {
	a.byte1(0xFF)
	at := a.modrm(2, Abs(0))
	a.Relocs = append(a.Relocs, Reloc{Off: at, Kind: Abs32, Sym: sym})
}

// JmpSym ist jmp dword [sym] (Sprungstelle zu einem Import).
func (a *Asm) JmpSym(sym string) {
	a.byte1(0xFF)
	at := a.modrm(4, Abs(0))
	a.Relocs = append(a.Relocs, Reloc{Off: at, Kind: Abs32, Sym: sym})
}

// LoadSym ist mov r, dword [sym+disp] mit einer absoluten Relocation
// (Funktionstabelle).
func (a *Asm) LoadSym(r Reg, base Reg, sym string, disp int32) {
	// mov r, [base*4 + disp32]: SIB mit Index base, Skalierung 4, ohne Basis
	a.byte1(0x8B, byte(r)<<3|0x04, 0x80|byte(base)<<3|0x05)
	at := len(a.B)
	a.imm32(disp)
	a.Relocs = append(a.Relocs, Reloc{Off: at, Kind: Abs32, Sym: sym})
}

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

// Ud2 löst eine Ausnahme „ungültiger Befehl“ aus.
func (a *Asm) Ud2() { a.byte1(0x0F, 0x0B) }
