package amd64

import (
	"encoding/binary"

	"github.com/lehrcode/tpwa/compiler/internal/obj"
)

// Windows-x64-Unwind-Daten (.pdata und .xdata in .rdata, Etappe 36).
//
// Jeder Bereich in .text bekommt einen 12-Byte-Eintrag RUNTIME_FUNCTION in
// .pdata (BeginAddress, EndAddress, UnwindInfoAddress als 32-Bit-RVA) und eine
// 4-Byte-ausgerichtete Struktur UNWIND_INFO in .rdata.

const (
	uwopPushNonvol    = 0
	uwopAllocLarge    = 1
	uwopAllocSmall    = 2
	uwopSetFPReg      = 3
	uwopSaveNonvol    = 4
	uwopSaveNonvolFar = 5
	uwopSaveXMM128    = 8
	uwopSaveXMM128Far = 9
)

// unwindCode beschreibt einen einzelnen Schritt im Prolog (Reihenfolge der
// Ausführung; encodeUnwind schreibt sie rückwärts nach CodeOffset).
type unwindCode struct {
	off  byte // Ende des Befehls relativ zum Funktionsanfang
	op   byte
	info byte
	val  uint32 // bei uwopAllocLarge: Framegröße; uwopSave…: Versatz
}

// funcUnwind hält die Marken einer Routine in .text und ihre Prolog-Schritte
// fest; die endgültigen Offsets stehen erst nach a.Finish() fest.
type funcUnwind struct {
	start, end Label
	// Standard-Prolog mit Frame-Zeiger rbp: push rbp (p1), mov rbp, rsp (p2),
	// optional sub rsp, frameBytes (p3).
	hasFrame   bool
	p1, p2, p3 Label
	frameBytes int32
	// saves: mit mov gesicherte Register (Registervariablen, Etappe 40).
	// Die Versätze von UWOP_SAVE_NONVOL/UWOP_SAVE_XMM128 zählen vorzeichenlos
	// ab dem Frame der Routine; mit rbp als Frame-Register wäre das rbp
	// selbst, die Plätze liegen aber darunter. Daher beschreiben die
	// Unwind-Daten solche Routinen ohne Frame-Register: Bezug ist rsp nach
	// sub rsp, n (im Rumpf fest), mov rbp, rsp braucht keinen Code (rbp
	// stellt UWOP_PUSH_NONVOL wieder her).
	saves []savedReg
	// Gesicherte Register ohne Frame-Zeiger (z. B. Hilfsroutinen $memmove/$memset)
	pushes []pushMark
}

type pushMark struct {
	after Label
	reg   Reg
}

// encodeUnwind erzeugt eine 4-Byte-ausgerichtete UNWIND_INFO-Struktur in .rdata
// und liefert ihren Offset in rdata.Data.
func (g *gen) encodeUnwind(u funcUnwind, rdata *obj.Section) int64 {
	begin := g.a.Offset(u.start)
	var codes []unwindCode
	var prologEnd int
	var frameReg byte

	if u.hasFrame {
		o1 := g.a.Offset(u.p1) - begin
		o2 := g.a.Offset(u.p2) - begin
		o3 := g.a.Offset(u.p3) - begin
		codes = append(codes, unwindCode{off: byte(o1), op: uwopPushNonvol, info: byte(RBP)})
		if len(u.saves) == 0 {
			frameReg = byte(RBP)
			codes = append(codes, unwindCode{off: byte(o2), op: uwopSetFPReg, info: 0})
		}
		if u.frameBytes > 0 {
			n := uint32(u.frameBytes)
			switch {
			case n <= 128:
				codes = append(codes, unwindCode{off: byte(o3), op: uwopAllocSmall, info: byte((n - 8) / 8)})
			case n <= 512*1024-8:
				codes = append(codes, unwindCode{off: byte(o3), op: uwopAllocLarge, info: 0, val: n / 8})
			default:
				codes = append(codes, unwindCode{off: byte(o3), op: uwopAllocLarge, info: 1, val: n})
			}
		}
		prologEnd = o3
		for _, s := range u.saves {
			o := g.a.Offset(s.after) - begin
			if o > 255 {
				panic("amd64: Prolog länger als 255 Byte")
			}
			off := uint32(u.frameBytes + s.off) // ab rsp nach sub rsp
			c := unwindCode{off: byte(o), val: off}
			switch {
			case s.isX && off/16 <= 0xFFFF:
				c.op, c.info, c.val = uwopSaveXMM128, byte(s.x), off/16
			case s.isX:
				c.op, c.info = uwopSaveXMM128Far, byte(s.x)
			case off/8 <= 0xFFFF:
				c.op, c.info, c.val = uwopSaveNonvol, byte(s.r), off/8
			default:
				c.op, c.info = uwopSaveNonvolFar, byte(s.r)
			}
			codes = append(codes, c)
			prologEnd = o
		}
	} else {
		for _, pm := range u.pushes {
			o := g.a.Offset(pm.after) - begin
			codes = append(codes, unwindCode{off: byte(o), op: uwopPushNonvol, info: byte(pm.reg)})
			prologEnd = o
		}
	}

	// Unwind-Codes in umgekehrter Reihenfolge (absteigender CodeOffset) als
	// 16-Bit-Slots schreiben.
	var slots []uint16
	for i := len(codes) - 1; i >= 0; i-- {
		c := codes[i]
		slots = append(slots, uint16(c.off)|uint16(c.op|c.info<<4)<<8)
		switch {
		case c.op == uwopAllocLarge && c.info == 0, c.op == uwopSaveNonvol, c.op == uwopSaveXMM128:
			slots = append(slots, uint16(c.val))
		case c.op == uwopAllocLarge, c.op == uwopSaveNonvolFar, c.op == uwopSaveXMM128Far:
			slots = append(slots, uint16(c.val), uint16(c.val>>16))
		}
	}
	for len(rdata.Data)%4 != 0 {
		rdata.Data = append(rdata.Data, 0)
	}
	off := int64(len(rdata.Data))
	rdata.Data = append(rdata.Data, 0x01, byte(prologEnd), byte(len(slots)), frameReg)
	for _, s := range slots {
		rdata.Data = binary.LittleEndian.AppendUint16(rdata.Data, s)
	}
	if len(slots)%2 != 0 {
		rdata.Data = append(rdata.Data, 0, 0) // auf 4 Byte ausrichten
	}
	return off
}

// buildPData baut den Abschnitt .pdata und trägt alle UNWIND_INFO-Einträge in
// .rdata ein. Alle Einträge müssen nach .text-Offset aufsteigend sein.
func (g *gen) buildPData(text, rdata *obj.Section) *obj.Section {
	pdata := &obj.Section{Name: ".pdata"}
	for _, u := range g.unwinds {
		begin := int64(g.a.Offset(u.start))
		end := int64(g.a.Offset(u.end))
		if end <= begin {
			continue
		}
		uwOff := g.encodeUnwind(u, rdata)
		at := int64(len(pdata.Data))
		pdata.Data = append(pdata.Data, make([]byte, 12)...)
		pdata.Relocs = append(pdata.Relocs,
			obj.Reloc{Off: at, Kind: obj.RVA32, Target: obj.Ref{Sec: text, Off: begin}},
			obj.Reloc{Off: at + 4, Kind: obj.RVA32, Target: obj.Ref{Sec: text, Off: end}},
			obj.Reloc{Off: at + 8, Kind: obj.RVA32, Target: obj.Ref{Sec: rdata, Off: uwOff}},
		)
	}
	return pdata
}
