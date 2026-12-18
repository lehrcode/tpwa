// Package amd64 erzeugt 64-Bit-x86-64-Maschinencode aus der IR (Ziel win64,
// Etappen 36 und 37): einen Encoder für die benutzten Befehle (asm.go) und
// den Codegenerator (gen.go, unwind.go, ...). Das Ergebnis ist ein neutrales
// obj.File, das das Paket pe als PE32+-.exe schreibt.
package amd64

import (
	"github.com/lehrcode/tpwa/compiler/internal/native"
)

// Reg ist ein 64-Bit-Ganzzahlregister (oder seine 32-/16-/8-Bit-Teilform).
type Reg uint8

// Ganzzahlregister in der Kodierung von x86-64 (Bit 3 kommt ins REX-Präfix).
const (
	RAX Reg = iota
	RCX
	RDX
	RBX
	RSP
	RBP
	RSI
	RDI
	R8
	R9
	R10
	R11
	R12
	R13
	R14
	R15
)

var regNames = [...]string{
	"rax", "rcx", "rdx", "rbx", "rsp", "rbp", "rsi", "rdi",
	"r8", "r9", "r10", "r11", "r12", "r13", "r14", "r15",
}

func (r Reg) String() string { return regNames[r] }

// Mem ist ein Speicheroperand: [Base+Disp], [Base+Index*Scale+Disp],
// [Index*Scale+Disp] oder RIP-relativ [rip+Sym+Disp] / [rip+Label]. Mit
// Abs ist Sym+Disp eine absolute 32-Bit-Adresse (Relocation Abs32, mit
// Vorzeichen erweitert, Etappe 40): [Sym+Disp], [Base+Sym+Disp],
// [Index*Scale+Sym+Disp] usw.
type Mem struct {
	Base     Reg
	HasBase  bool
	Index    Reg
	Scale    uint8 // 0 (kein Index), 1, 2, 4 oder 8
	Disp     int32
	Sym      string
	Abs      bool
	Label    Label
	HasLabel bool
}

// At ist [r+disp].
func At(r Reg, disp int32) Mem { return Mem{Base: r, HasBase: true, Disp: disp} }

// RipSym ist [rip+sym+disp] (RIP-relative Adressierung auf Daten/Importe).
func RipSym(sym string, disp int32) Mem { return Mem{Sym: sym, Disp: disp} }

// RipLabel ist [rip+l] (RIP-relative Adressierung auf eine Marke im Code).
func RipLabel(l Label) Mem { return Mem{Label: l, HasLabel: true} }

// WithIndex liefert den Operanden mit Index r*scale (1, 2, 4 oder 8; r != RSP).
func (m Mem) WithIndex(r Reg, scale uint8) Mem {
	if r == RSP || scale == 0 || scale&(scale-1) != 0 || scale > 8 {
		panic("amd64: ungültiger Index")
	}
	m.Index, m.Scale = r, scale
	return m
}

// Off liefert den Operanden um d Byte verschoben.
func (m Mem) Off(d int32) Mem { m.Disp += d; return m }

// Cond ist eine Bedingung für Jcc, SETcc und CMOVcc.
type Cond uint8

// Bedingungen in der Kodierung von x86-64.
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

// RelocKind, Reloc, Label und TextSym kommen aus dem gemeinsamen Paket native.
type (
	RelocKind = native.RelocKind
	Reloc     = native.Reloc
	Label     = native.Label
)

const (
	Abs32   = native.Abs32
	Rel32   = native.Rel32
	Abs64   = native.Abs64
	TextSym = native.TextSym
)

// Asm sammelt 64-Bit-x86-64-Maschinencode über native.Buf.
type Asm struct {
	native.Buf
}

func fitsInt8(v int32) bool { return v >= -128 && v <= 127 }

// rex schreibt ein REX-Präfix, wenn W/R/X/B oder force (für spl/bpl/sil/dil)
// gesetzt sind.
func (a *Asm) rex(w bool, r, x, b uint8, force bool) {
	v := byte(0x40)
	if w {
		v |= 0x08
	}
	if r >= 8 {
		v |= 0x04
	}
	if x >= 8 {
		v |= 0x02
	}
	if b >= 8 {
		v |= 0x01
	}
	if v != 0x40 || force {
		a.Emit(v)
	}
}

func (a *Asm) rexR(w bool, reg, rm uint8, force bool) { a.rex(w, reg, 0, rm, force) }

func (a *Asm) rexM(w bool, reg uint8, m Mem, force bool) {
	var x, b uint8
	if m.Scale != 0 {
		x = uint8(m.Index)
	}
	if m.HasBase {
		b = uint8(m.Base)
	}
	a.rex(w, reg, x, b, force)
}

func scaleBits(scale uint8) byte {
	switch scale {
	case 1:
		return 0
	case 2:
		return 1
	case 4:
		return 2
	case 8:
		return 3
	default:
		panic("amd64: ungültige Skalierung")
	}
}

// modrm schreibt ModRM (und SIB, Displacement) für einen Speicheroperanden;
// immBytes ist die Länge eines nachfolgenden Immediate-Operanden im selben
// Befehl (wird bei RIP-relativer Adressierung vom Displacement abgezogen).
func (a *Asm) modrm(reg uint8, m Mem, immBytes int32) int {
	reg &= 7
	if !m.HasBase {
		if m.Scale != 0 || m.Abs {
			// [index*s + disp32] über SIB mit mod=00, base=5 (ohne Index:
			// index=4)
			sib := byte(4<<3 | 5)
			if m.Scale != 0 {
				sib = scaleBits(m.Scale)<<6 | (byte(m.Index)&7)<<3 | 5
			}
			a.Emit(0x04|reg<<3, sib)
			at := len(a.B)
			a.Imm32(m.Disp)
			if m.Abs {
				a.AddReloc(at, Abs32, m.Sym)
			}
			return at
		}
		// RIP-relativ: mod=00, rm=101 -> [rip + disp32]
		a.Emit(0x05 | reg<<3)
		at := len(a.B)
		if m.HasLabel {
			if immBytes != 0 {
				panic("amd64: RipLabel mit Immediate nicht unterstützt")
			}
			a.Rel32(m.Label)
			return at
		}
		a.Imm32(m.Disp - immBytes)
		if m.Sym != "" {
			a.AddReloc(at, Rel32, m.Sym)
		}
		return at
	}
	base := byte(m.Base) & 7
	var mod byte
	switch {
	case m.Abs:
		mod = 2 // disp32 mit Relocation
	case m.Disp == 0 && base != 5: // RBP (5) und R13 (13) brauchen disp8=0
		mod = 0
	case fitsInt8(m.Disp):
		mod = 1
	default:
		mod = 2
	}
	switch {
	case m.Scale != 0:
		a.Emit(mod<<6|reg<<3|4, scaleBits(m.Scale)<<6|(byte(m.Index)&7)<<3|base)
	case base == 4: // RSP (4) und R12 (12) brauchen SIB 0x24
		a.Emit(mod<<6|reg<<3|4, 0x24)
	default:
		a.Emit(mod<<6 | reg<<3 | base)
	}
	switch mod {
	case 1:
		a.Emit(byte(int8(m.Disp)))
	case 2:
		at := len(a.B)
		a.Imm32(m.Disp)
		if m.Abs {
			a.AddReloc(at, Abs32, m.Sym)
		}
		return at
	}
	return -1
}

func (a *Asm) modrmReg(reg, rm uint8) { a.Emit(0xC0 | (reg&7)<<3 | (rm & 7)) }

// ---------------------------------------------------------------------------
// Datentransport

// MovRI32 ist mov r32, imm32 (setzt die oberen 32 Bit auf 0).
func (a *Asm) MovRI32(r Reg, v int32) {
	a.rex(false, 0, 0, uint8(r), false)
	a.Emit(0xB8 + byte(r)&7)
	a.Imm32(v)
}

// MovRI64 ist mov r64, imm64.
func (a *Asm) MovRI64(r Reg, v int64) {
	a.rex(true, 0, 0, uint8(r), false)
	a.Emit(0xB8 + byte(r)&7)
	a.Imm64(v)
}

// MovRI64Sign ist mov r64, sign-extended imm32 (7 Byte statt 10).
func (a *Asm) MovRI64Sign(r Reg, v int32) {
	a.rex(true, 0, 0, uint8(r), false)
	a.Emit(0xC7)
	a.modrmReg(0, uint8(r))
	a.Imm32(v)
}

// MovRR32 ist mov dst32, src32 (setzt die oberen 32 Bit auf 0).
func (a *Asm) MovRR32(dst, src Reg) {
	a.rexR(false, uint8(src), uint8(dst), false)
	a.Emit(0x89)
	a.modrmReg(uint8(src), uint8(dst))
}

// MovRR64 ist mov dst64, src64.
func (a *Asm) MovRR64(dst, src Reg) {
	a.rexR(true, uint8(src), uint8(dst), false)
	a.Emit(0x89)
	a.modrmReg(uint8(src), uint8(dst))
}

// Load32 ist mov r32, dword [m] (setzt die oberen 32 Bit auf 0).
func (a *Asm) Load32(r Reg, m Mem) {
	a.rexM(false, uint8(r), m, false)
	a.Emit(0x8B)
	a.modrm(uint8(r), m, 0)
}

// Load64 ist mov r64, qword [m].
func (a *Asm) Load64(r Reg, m Mem) {
	a.rexM(true, uint8(r), m, false)
	a.Emit(0x8B)
	a.modrm(uint8(r), m, 0)
}

// Store32 ist mov dword [m], r32.
func (a *Asm) Store32(m Mem, r Reg) {
	a.rexM(false, uint8(r), m, false)
	a.Emit(0x89)
	a.modrm(uint8(r), m, 0)
}

// Store64 ist mov qword [m], r64.
func (a *Asm) Store64(m Mem, r Reg) {
	a.rexM(true, uint8(r), m, false)
	a.Emit(0x89)
	a.modrm(uint8(r), m, 0)
}

// Store16 ist mov word [m], r16.
func (a *Asm) Store16(m Mem, r Reg) {
	a.Emit(0x66)
	a.rexM(false, uint8(r), m, false)
	a.Emit(0x89)
	a.modrm(uint8(r), m, 0)
}

// Store8 ist mov byte [m], r8 (alle 16 Register über REX erreichbar).
func (a *Asm) Store8(m Mem, r Reg) {
	a.rexM(false, uint8(r), m, r >= 4 && r <= 7)
	a.Emit(0x88)
	a.modrm(uint8(r), m, 0)
}

// StoreI8 ist mov byte [m], imm8.
func (a *Asm) StoreI8(m Mem, v int8) {
	a.rexM(false, 0, m, false)
	a.Emit(0xC6)
	a.modrm(0, m, 1)
	a.Emit(byte(v))
}

// StoreI16 ist mov word [m], imm16.
func (a *Asm) StoreI16(m Mem, v int16) {
	a.Emit(0x66)
	a.rexM(false, 0, m, false)
	a.Emit(0xC7)
	a.modrm(0, m, 2)
	a.Imm16(uint16(v))
}

// StoreI32 ist mov dword [m], imm32.
func (a *Asm) StoreI32(m Mem, v int32) {
	a.rexM(false, 0, m, false)
	a.Emit(0xC7)
	a.modrm(0, m, 4)
	a.Imm32(v)
}

// StoreI64 ist mov qword [m], sign-extended imm32.
func (a *Asm) StoreI64(m Mem, v int32) {
	a.rexM(true, 0, m, false)
	a.Emit(0xC7)
	a.modrm(0, m, 4)
	a.Imm32(v)
}

// Movzx8 ist movzx r32, byte [m] (setzt die oberen 32 Bit auf 0).
func (a *Asm) Movzx8(r Reg, m Mem) {
	a.rexM(false, uint8(r), m, false)
	a.Emit(0x0F, 0xB6)
	a.modrm(uint8(r), m, 0)
}

// Movsx8 ist movsx r32, byte [m].
func (a *Asm) Movsx8(r Reg, m Mem) {
	a.rexM(false, uint8(r), m, false)
	a.Emit(0x0F, 0xBE)
	a.modrm(uint8(r), m, 0)
}

// Movsx8_64 ist movsx r64, byte [m].
func (a *Asm) Movsx8_64(r Reg, m Mem) {
	a.rexM(true, uint8(r), m, false)
	a.Emit(0x0F, 0xBE)
	a.modrm(uint8(r), m, 0)
}

// Movzx16 ist movzx r32, word [m] (setzt die oberen 32 Bit auf 0).
func (a *Asm) Movzx16(r Reg, m Mem) {
	a.rexM(false, uint8(r), m, false)
	a.Emit(0x0F, 0xB7)
	a.modrm(uint8(r), m, 0)
}

// Movsx16 ist movsx r32, word [m].
func (a *Asm) Movsx16(r Reg, m Mem) {
	a.rexM(false, uint8(r), m, false)
	a.Emit(0x0F, 0xBF)
	a.modrm(uint8(r), m, 0)
}

// Movsx16_64 ist movsx r64, word [m].
func (a *Asm) Movsx16_64(r Reg, m Mem) {
	a.rexM(true, uint8(r), m, false)
	a.Emit(0x0F, 0xBF)
	a.modrm(uint8(r), m, 0)
}

// Movsxd ist movsxd r64, dword [m].
func (a *Asm) Movsxd(r Reg, m Mem) {
	a.rexM(true, uint8(r), m, false)
	a.Emit(0x63)
	a.modrm(uint8(r), m, 0)
}

// MovzxRR8 ist movzx dst32, src8 (setzt die oberen 32 Bit auf 0).
func (a *Asm) MovzxRR8(dst, src Reg) {
	a.rexR(false, uint8(dst), uint8(src), src >= 4 && src <= 7)
	a.Emit(0x0F, 0xB6)
	a.modrmReg(uint8(dst), uint8(src))
}

// MovsxRR8 ist movsx dst32, src8.
func (a *Asm) MovsxRR8(dst, src Reg) {
	a.rexR(false, uint8(dst), uint8(src), src >= 4 && src <= 7)
	a.Emit(0x0F, 0xBE)
	a.modrmReg(uint8(dst), uint8(src))
}

// MovsxRR8_64 ist movsx dst64, src8.
func (a *Asm) MovsxRR8_64(dst, src Reg) {
	a.rexR(true, uint8(dst), uint8(src), false)
	a.Emit(0x0F, 0xBE)
	a.modrmReg(uint8(dst), uint8(src))
}

// MovzxRR16 ist movzx dst32, src16.
func (a *Asm) MovzxRR16(dst, src Reg) {
	a.rexR(false, uint8(dst), uint8(src), false)
	a.Emit(0x0F, 0xB7)
	a.modrmReg(uint8(dst), uint8(src))
}

// MovsxRR16 ist movsx dst32, src16.
func (a *Asm) MovsxRR16(dst, src Reg) {
	a.rexR(false, uint8(dst), uint8(src), false)
	a.Emit(0x0F, 0xBF)
	a.modrmReg(uint8(dst), uint8(src))
}

// MovsxRR16_64 ist movsx dst64, src16.
func (a *Asm) MovsxRR16_64(dst, src Reg) {
	a.rexR(true, uint8(dst), uint8(src), false)
	a.Emit(0x0F, 0xBF)
	a.modrmReg(uint8(dst), uint8(src))
}

// MovsxdRR ist movsxd dst64, src32.
func (a *Asm) MovsxdRR(dst, src Reg) {
	a.rexR(true, uint8(dst), uint8(src), false)
	a.Emit(0x63)
	a.modrmReg(uint8(dst), uint8(src))
}

// Lea ist lea r64, [m].
func (a *Asm) Lea(r Reg, m Mem) {
	a.rexM(true, uint8(r), m, false)
	a.Emit(0x8D)
	a.modrm(uint8(r), m, 0)
}

// PushR ist push r64.
func (a *Asm) PushR(r Reg) {
	a.rex(false, 0, 0, uint8(r), false)
	a.Emit(0x50 + byte(r)&7)
}

// PopR ist pop r64.
func (a *Asm) PopR(r Reg) {
	a.rex(false, 0, 0, uint8(r), false)
	a.Emit(0x58 + byte(r)&7)
}

// PushI ist push imm (64 Bit, vorzeichenerweitert aus imm8 oder imm32).
func (a *Asm) PushI(v int32) {
	if fitsInt8(v) {
		a.Emit(0x6A, byte(int8(v)))
		return
	}
	a.Emit(0x68)
	a.Imm32(v)
}

// ---------------------------------------------------------------------------
// Rechnen

// AluRR32 ist op dst32, src32.
func (a *Asm) AluRR32(op Alu, dst, src Reg) {
	a.rexR(false, uint8(src), uint8(dst), false)
	a.Emit(byte(op)<<3 | 0x01)
	a.modrmReg(uint8(src), uint8(dst))
}

// AluRR64 ist op dst64, src64.
func (a *Asm) AluRR64(op Alu, dst, src Reg) {
	a.rexR(true, uint8(src), uint8(dst), false)
	a.Emit(byte(op)<<3 | 0x01)
	a.modrmReg(uint8(src), uint8(dst))
}

func (a *Asm) aluRI(w bool, op Alu, r Reg, v int32) {
	a.rex(w, 0, 0, uint8(r), false)
	if fitsInt8(v) {
		a.Emit(0x83)
		a.modrmReg(uint8(op), uint8(r))
		a.Emit(byte(int8(v)))
		return
	}
	a.Emit(0x81)
	a.modrmReg(uint8(op), uint8(r))
	a.Imm32(v)
}

// AluRI32 ist op r32, imm.
func (a *Asm) AluRI32(op Alu, r Reg, v int32) { a.aluRI(false, op, r, v) }

// AluRI64 ist op r64, sign-extended imm.
func (a *Asm) AluRI64(op Alu, r Reg, v int32) { a.aluRI(true, op, r, v) }

// AluRM32 ist op r32, dword [m].
func (a *Asm) AluRM32(op Alu, r Reg, m Mem) {
	a.rexM(false, uint8(r), m, false)
	a.Emit(byte(op)<<3 | 0x03)
	a.modrm(uint8(r), m, 0)
}

// AluRM64 ist op r64, qword [m].
func (a *Asm) AluRM64(op Alu, r Reg, m Mem) {
	a.rexM(true, uint8(r), m, false)
	a.Emit(byte(op)<<3 | 0x03)
	a.modrm(uint8(r), m, 0)
}

// AluMR ist op [m], r mit size Byte (1, 2, 4 oder 8).
func (a *Asm) AluMR(op Alu, m Mem, r Reg, size int) {
	switch size {
	case 1:
		a.rexM(false, uint8(r), m, r >= 4 && r <= 7)
		a.Emit(byte(op) << 3)
		a.modrm(uint8(r), m, 0)
	case 2:
		a.Emit(0x66)
		a.rexM(false, uint8(r), m, false)
		a.Emit(byte(op)<<3 | 0x01)
		a.modrm(uint8(r), m, 0)
	case 4:
		a.rexM(false, uint8(r), m, false)
		a.Emit(byte(op)<<3 | 0x01)
		a.modrm(uint8(r), m, 0)
	case 8:
		a.rexM(true, uint8(r), m, false)
		a.Emit(byte(op)<<3 | 0x01)
		a.modrm(uint8(r), m, 0)
	default:
		panic("amd64: ungültige Operandengröße")
	}
}

// AluMI ist op [m], imm mit size Byte (1, 2, 4 oder 8); imm8 mit Vorzeichen,
// wo es passt.
func (a *Asm) AluMI(op Alu, m Mem, v int32, size int) {
	switch size {
	case 1:
		a.rexM(false, 0, m, false)
		a.Emit(0x80)
		a.modrm(uint8(op), m, 1)
		a.Emit(byte(v))
		return
	case 2:
		a.Emit(0x66)
		v = int32(int16(v))
	}
	w := size == 8
	a.rexM(w, 0, m, false)
	if fitsInt8(v) {
		a.Emit(0x83)
		a.modrm(uint8(op), m, 1)
		a.Emit(byte(int8(v)))
		return
	}
	a.Emit(0x81)
	if size == 2 {
		a.modrm(uint8(op), m, 2)
		a.Imm16(uint16(v))
	} else {
		a.modrm(uint8(op), m, 4)
		a.Imm32(v)
	}
}

// IncR32 ist inc/dec r32 (FF /0 bzw. FF /1; 0x40+r gibt es auf x86-64 nicht).
func (a *Asm) IncR32(r Reg, dec bool) {
	d := uint8(0)
	if dec {
		d = 1
	}
	a.rex(false, 0, 0, uint8(r), false)
	a.Emit(0xFF)
	a.modrmReg(d, uint8(r))
}

// IncR64 ist inc/dec r64.
func (a *Asm) IncR64(r Reg, dec bool) {
	d := uint8(0)
	if dec {
		d = 1
	}
	a.rex(true, 0, 0, uint8(r), false)
	a.Emit(0xFF)
	a.modrmReg(d, uint8(r))
}

// IncM ist inc/dec [m] mit size Byte (1, 2, 4 oder 8).
func (a *Asm) IncM(m Mem, size int, dec bool) {
	d := uint8(0)
	if dec {
		d = 1
	}
	switch size {
	case 1:
		a.rexM(false, 0, m, false)
		a.Emit(0xFE)
	case 2:
		a.Emit(0x66)
		a.rexM(false, 0, m, false)
		a.Emit(0xFF)
	case 4:
		a.rexM(false, 0, m, false)
		a.Emit(0xFF)
	case 8:
		a.rexM(true, 0, m, false)
		a.Emit(0xFF)
	default:
		panic("amd64: ungültige Operandengröße")
	}
	a.modrm(d, m, 0)
}

// Imul32 ist imul dst32, src32.
func (a *Asm) Imul32(dst, src Reg) {
	a.rexR(false, uint8(dst), uint8(src), false)
	a.Emit(0x0F, 0xAF)
	a.modrmReg(uint8(dst), uint8(src))
}

// Imul64 ist imul dst64, src64.
func (a *Asm) Imul64(dst, src Reg) {
	a.rexR(true, uint8(dst), uint8(src), false)
	a.Emit(0x0F, 0xAF)
	a.modrmReg(uint8(dst), uint8(src))
}

// ImulRM32 ist imul r32, dword [m].
func (a *Asm) ImulRM32(r Reg, m Mem) {
	a.rexM(false, uint8(r), m, false)
	a.Emit(0x0F, 0xAF)
	a.modrm(uint8(r), m, 0)
}

// ImulRM64 ist imul r64, qword [m].
func (a *Asm) ImulRM64(r Reg, m Mem) {
	a.rexM(true, uint8(r), m, false)
	a.Emit(0x0F, 0xAF)
	a.modrm(uint8(r), m, 0)
}

func (a *Asm) imulRRI(w bool, dst, src Reg, v int32) {
	a.rexR(w, uint8(dst), uint8(src), false)
	if fitsInt8(v) {
		a.Emit(0x6B)
		a.modrmReg(uint8(dst), uint8(src))
		a.Emit(byte(int8(v)))
		return
	}
	a.Emit(0x69)
	a.modrmReg(uint8(dst), uint8(src))
	a.Imm32(v)
}

// ImulRRI32 ist imul dst32, src32, imm.
func (a *Asm) ImulRRI32(dst, src Reg, v int32) { a.imulRRI(false, dst, src, v) }

// ImulRRI64 ist imul dst64, src64, sign-extended imm.
func (a *Asm) ImulRRI64(dst, src Reg, v int32) { a.imulRRI(true, dst, src, v) }

func (a *Asm) grp3R(w bool, digit uint8, r Reg) {
	a.rex(w, 0, 0, uint8(r), false)
	a.Emit(0xF7)
	a.modrmReg(digit, uint8(r))
}

// Not32/Not64, Neg32/Neg64, MulR32/MulR64, ImulR32/ImulR64, Div32/Div64, Idiv32/Idiv64.
func (a *Asm) Not32(r Reg)   { a.grp3R(false, 2, r) }
func (a *Asm) Not64(r Reg)   { a.grp3R(true, 2, r) }
func (a *Asm) Neg32(r Reg)   { a.grp3R(false, 3, r) }
func (a *Asm) Neg64(r Reg)   { a.grp3R(true, 3, r) }
func (a *Asm) MulR32(r Reg)  { a.grp3R(false, 4, r) }
func (a *Asm) MulR64(r Reg)  { a.grp3R(true, 4, r) }
func (a *Asm) ImulR32(r Reg) { a.grp3R(false, 5, r) }
func (a *Asm) ImulR64(r Reg) { a.grp3R(true, 5, r) }
func (a *Asm) Div32(r Reg)   { a.grp3R(false, 6, r) }
func (a *Asm) Div64(r Reg)   { a.grp3R(true, 6, r) }
func (a *Asm) Idiv32(r Reg)  { a.grp3R(false, 7, r) }
func (a *Asm) Idiv64(r Reg)  { a.grp3R(true, 7, r) }

// Cdq erweitert eax mit Vorzeichen nach edx:eax.
func (a *Asm) Cdq() { a.Emit(0x99) }

// Cqo erweitert rax mit Vorzeichen nach rdx:rax.
func (a *Asm) Cqo() { a.Emit(0x48, 0x99) }

func (a *Asm) shiftRI(w bool, op Shift, r Reg, n uint8) {
	a.rex(w, 0, 0, uint8(r), false)
	if n == 1 {
		a.Emit(0xD1)
		a.modrmReg(uint8(op), uint8(r))
		return
	}
	a.Emit(0xC1)
	a.modrmReg(uint8(op), uint8(r))
	a.Emit(n)
}

// ShiftRI32 ist shl/shr/sar/rcl r32, n.
func (a *Asm) ShiftRI32(op Shift, r Reg, n uint8) { a.shiftRI(false, op, r, n) }

// ShiftRI64 ist shl/shr/sar/rcl r64, n.
func (a *Asm) ShiftRI64(op Shift, r Reg, n uint8) { a.shiftRI(true, op, r, n) }

// ShiftCL32 ist shl/shr/sar r32, cl.
func (a *Asm) ShiftCL32(op Shift, r Reg) {
	a.rex(false, 0, 0, uint8(r), false)
	a.Emit(0xD3)
	a.modrmReg(uint8(op), uint8(r))
}

// ShiftCL64 ist shl/shr/sar r64, cl.
func (a *Asm) ShiftCL64(op Shift, r Reg) {
	a.rex(true, 0, 0, uint8(r), false)
	a.Emit(0xD3)
	a.modrmReg(uint8(op), uint8(r))
}

// Test32 ist test x32, y32.
func (a *Asm) Test32(x, y Reg) {
	a.rexR(false, uint8(y), uint8(x), false)
	a.Emit(0x85)
	a.modrmReg(uint8(y), uint8(x))
}

// Test64 ist test x64, y64.
func (a *Asm) Test64(x, y Reg) {
	a.rexR(true, uint8(y), uint8(x), false)
	a.Emit(0x85)
	a.modrmReg(uint8(y), uint8(x))
}

// TestRI32 ist test r32, imm32.
func (a *Asm) TestRI32(r Reg, v int32) {
	a.rex(false, 0, 0, uint8(r), false)
	a.Emit(0xF7)
	a.modrmReg(0, uint8(r))
	a.Imm32(v)
}

// TestRI64 ist test r64, sign-extended imm32.
func (a *Asm) TestRI64(r Reg, v int32) {
	a.rex(true, 0, 0, uint8(r), false)
	a.Emit(0xF7)
	a.modrmReg(0, uint8(r))
	a.Imm32(v)
}

// TestMR32 ist test dword [m], r32.
func (a *Asm) TestMR32(m Mem, r Reg) {
	a.rexM(false, uint8(r), m, false)
	a.Emit(0x85)
	a.modrm(uint8(r), m, 0)
}

// TestMR64 ist test qword [m], r64.
func (a *Asm) TestMR64(m Mem, r Reg) {
	a.rexM(true, uint8(r), m, false)
	a.Emit(0x85)
	a.modrm(uint8(r), m, 0)
}

// Setcc ist setcc r8 (alle 16 Register).
func (a *Asm) Setcc(c Cond, r Reg) {
	a.rex(false, 0, 0, uint8(r), r >= 4 && r <= 7)
	a.Emit(0x0F, 0x90+byte(c))
	a.modrmReg(0, uint8(r))
}

// Cmovcc32 ist cmovcc dst32, src32.
func (a *Asm) Cmovcc32(c Cond, dst, src Reg) {
	a.rexR(false, uint8(dst), uint8(src), false)
	a.Emit(0x0F, 0x40+byte(c))
	a.modrmReg(uint8(dst), uint8(src))
}

// Cmovcc64 ist cmovcc dst64, src64.
func (a *Asm) Cmovcc64(c Cond, dst, src Reg) {
	a.rexR(true, uint8(dst), uint8(src), false)
	a.Emit(0x0F, 0x40+byte(c))
	a.modrmReg(uint8(dst), uint8(src))
}

// ---------------------------------------------------------------------------
// Sprünge und Aufrufe

// Jcc ist jcc zur Marke (rel32, mit Relax wenn möglich rel8).
func (a *Asm) Jcc(c Cond, l Label) { a.JccByte(byte(c), l) }

// Call ist call rel32 zur Marke.
func (a *Asm) Call(l Label) { a.Emit(0xE8); a.Rel32(l) }

// CallR ist call r64.
func (a *Asm) CallR(r Reg) {
	a.rex(false, 0, 0, uint8(r), false)
	a.Emit(0xFF)
	a.modrmReg(2, uint8(r))
}

// CallM ist call qword [m].
func (a *Asm) CallM(m Mem) {
	a.rexM(false, 0, m, false)
	a.Emit(0xFF)
	a.modrm(2, m, 0)
}

// CallSym ist call qword [rip+sym] (Import über die Importadressentabelle).
func (a *Asm) CallSym(sym string) { a.CallM(RipSym(sym, 0)) }

// JmpR ist jmp r64.
func (a *Asm) JmpR(r Reg) {
	a.rex(false, 0, 0, uint8(r), false)
	a.Emit(0xFF)
	a.modrmReg(4, uint8(r))
}

// JmpM ist jmp qword [m].
func (a *Asm) JmpM(m Mem) {
	a.rexM(false, 0, m, false)
	a.Emit(0xFF)
	a.modrm(4, m, 0)
}

// JmpSym ist jmp qword [rip+sym] (Sprungstelle zu einem Import).
func (a *Asm) JmpSym(sym string) { a.JmpM(RipSym(sym, 0)) }

// Ret ist ret.
func (a *Asm) Ret() { a.Emit(0xC3) }

// RepMovsb kopiert rcx Bytes von [rsi] nach [rdi].
func (a *Asm) RepMovsb() { a.Emit(0xF3, 0xA4) }

// RepStosb füllt rcx Bytes ab [rdi] mit al.
func (a *Asm) RepStosb() { a.Emit(0xF3, 0xAA) }

// Cld löscht das Richtungsflag.
func (a *Asm) Cld() { a.Emit(0xFC) }

// Std setzt das Richtungsflag.
func (a *Asm) Std() { a.Emit(0xFD) }

// Nop ist ein 1-Byte-Leerbefehl.
func (a *Asm) Nop() { a.Emit(0x90) }

// Ud2 löst eine Ausnahme „ungültiger Befehl“ aus.
func (a *Asm) Ud2() { a.Emit(0x0F, 0x0B) }

// Syscall ist der Systemaufruf unter Linux (Etappe 55); er verändert rax,
// rcx und r11.
func (a *Asm) Syscall() { a.Emit(0x0F, 0x05) }

// ---------------------------------------------------------------------------
// SSE2

// XReg ist ein SSE-Register (xmm0 bis xmm15).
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
	XMM8
	XMM9
	XMM10
	XMM11
	XMM12
	XMM13
	XMM14
	XMM15
)

// SSE ist ein SSE2-Befehl: Pflichtpräfix (F2, F3, 66) und Opcode hinter 0F.
type SSE uint16

// SSE2-Befehle. Mit „st“ die Richtung Register → Speicher.
const (
	MOVSD     SSE = 0xF210 // xmm ← xmm/m64
	MOVSDst   SSE = 0xF211 // m64 ← xmm
	MOVSS     SSE = 0xF310 // xmm ← xmm/m32
	MOVSSst   SSE = 0xF311 // m32 ← xmm
	MOVQtoX   SSE = 0x666E // xmm ← r/m64 (mit REX.W; ohne W: r/m32)
	MOVQfromX SSE = 0x667E // r/m64 ← xmm (mit REX.W; ohne W: r/m32)
	MOVQ      SSE = 0xF37E // xmm ← xmm/m64
	SQRTSD    SSE = 0xF251
	ADDSD     SSE = 0xF258
	MULSD     SSE = 0xF259
	CVTSD2SS  SSE = 0xF25A
	CVTSS2SD  SSE = 0xF35A
	SUBSD     SSE = 0xF25C
	DIVSD     SSE = 0xF25E
	CVTSI2SD  SSE = 0xF22A // xmm ← r/m32 (mit REX.W: r/m64)
	CVTTSD2SI SSE = 0xF22C // r32 ← xmm/m64 (mit REX.W: r64)
	CVTSD2SI  SSE = 0xF22D // r32 ← xmm/m64 gerundet (mit REX.W: r64)
	UCOMISD   SSE = 0x662E
	ANDPD     SSE = 0x6654
	ORPD      SSE = 0x6656
	XORPD     SSE = 0x6657
	MOVAPD    SSE = 0x6628 // xmm ← xmm/m128 (ganzes Register)
	MOVAPDst  SSE = 0x6629 // m128 ← xmm (ausgerichtet)
	MOVDQU    SSE = 0xF36F // xmm ← m128
	MOVDQUst  SSE = 0xF37F // m128 ← xmm
	PCMPEQB   SSE = 0x6674
	PMOVMSKB  SSE = 0x66D7 // r32 ← xmm
	PAND      SSE = 0x66DB
	PANDN     SSE = 0x66DF // xmm = (not xmm) and xmm/m128
	POR       SSE = 0x66EB
	PXOR      SSE = 0x66EF
)

// SseRR ist op reg, rm (ohne REX.W; REX steht hinter dem Pflichtpräfix vor 0F).
func (a *Asm) SseRR(op SSE, reg, rm uint8) {
	a.Emit(byte(op >> 8))
	a.rexR(false, reg, rm, false)
	a.Emit(0x0F, byte(op))
	a.modrmReg(reg, rm)
}

// SseRR64 ist op reg, rm mit REX.W (z. B. cvtsi2sd xmm, r64; movq xmm, r64).
func (a *Asm) SseRR64(op SSE, reg, rm uint8) {
	a.Emit(byte(op >> 8))
	a.rexR(true, reg, rm, false)
	a.Emit(0x0F, byte(op))
	a.modrmReg(reg, rm)
}

// SseRM ist op reg, [m] bzw. op [m], reg (ohne REX.W).
func (a *Asm) SseRM(op SSE, reg uint8, m Mem) {
	a.Emit(byte(op >> 8))
	a.rexM(false, reg, m, false)
	a.Emit(0x0F, byte(op))
	a.modrm(reg, m, 0)
}

// SseRM64 ist op reg, [m] bzw. op [m], reg mit REX.W (z. B. cvtsi2sd xmm, qword [m]).
func (a *Asm) SseRM64(op SSE, reg uint8, m Mem) {
	a.Emit(byte(op >> 8))
	a.rexM(true, reg, m, false)
	a.Emit(0x0F, byte(op))
	a.modrm(reg, m, 0)
}
