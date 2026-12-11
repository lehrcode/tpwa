package amd64

import (
	"encoding/binary"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/compiler/internal/obj"
)

// Sprungtabellen für case (Etappe 45): Ein ir.Switch prüft den Selektor
// gegen die Spanne der Marken und springt über eine Tabelle von
// Code-Adressen in .rdata (8 Byte je Eintrag).

// tableReserve ist der Platz, den .text und .rdata hinter den Daten
// höchstens brauchen, damit die Tabellen noch unter 2 GB liegen
// (gen.absTables).
const tableReserve = 256 << 20

// jumpTable ist eine Sprungtabelle in .rdata: ihr Versatz im
// Konstantenbereich (gen.pool) und je Eintrag die Marke des Ziels.
type jumpTable struct {
	off     int32
	targets []Label
}

// switchTo übersetzt den Abschluss Switch.
func (g *gen) switchTo(t ir.Switch, labels map[*ir.Block]Label) {
	a := &g.a
	def := labels[t.Default]
	last := int32(len(t.Targets) - 1)
	var v *val
	var r Reg
	switch {
	case t.Sel.VT() == ir.I64:
		v = g.eval(t.Sel)
		switch {
		case t.Lo == 0:
			r = g.readReg(v, maskAll)
		case t.Lo == int64(int32(t.Lo)):
			r = g.toReg(v, maskAll)
			a.AluRI64(SUB, r, int32(t.Lo))
		default:
			r = g.toReg(v, maskAll)
			pin(v)
			lo := g.alloc(maskAll)
			unpin(v)
			a.MovRI64(lo, t.Lo)
			a.AluRR64(SUB, r, lo)
		}
		a.AluRI64(CMP, r, last)
	case t.Lo == 0:
		// als Index zählt das ganze Register, ein I32-Wert gilt aber nur
		// in den unteren 32 Bit
		v = g.eval(ir.Un{Op: ir.ExtU64, X: t.Sel})
		r = g.readReg(v, maskAll)
		a.AluRI32(CMP, r, last)
	default:
		v = g.eval(t.Sel)
		r = g.toReg(v, maskAll)
		a.AluRI32(SUB, r, int32(t.Lo)) // obere 32 Bit sind danach 0
		a.AluRI32(CMP, r, last)
	}
	a.Jcc(CondA, def)
	off := g.jumpTable(t, labels)
	m := RipSym(rdataSym, off)
	if g.absTables {
		m.Abs = true
	} else {
		pin(v)
		base := g.alloc(maskAll)
		unpin(v)
		a.Lea(base, m)
		m = At(base, 0)
	}
	a.JmpM(m.WithIndex(r, 8))
	g.release(v)
}

// jumpTable legt die Tabelle von t in .rdata an und liefert ihren Versatz;
// den Inhalt trägt fillTables ein, wenn die Lage des Codes feststeht.
func (g *gen) jumpTable(t ir.Switch, labels map[*ir.Block]Label) int32 {
	for len(g.pool)%8 != 0 {
		g.pool = append(g.pool, 0)
	}
	jt := jumpTable{off: int32(len(g.pool)), targets: make([]Label, len(t.Targets))}
	for i, b := range t.Targets {
		jt.targets[i] = labels[b]
	}
	g.pool = append(g.pool, make([]byte, 8*len(jt.targets))...)
	g.jumpTables = append(g.jumpTables, jt)
	return jt.off
}

// fillTables trägt die Code-Adressen in die Sprungtabellen ein (nach
// Finish).
func (g *gen) fillTables(text, rdata *obj.Section) {
	for _, jt := range g.jumpTables {
		for i, l := range jt.targets {
			at := int64(jt.off) + 8*int64(i)
			binary.LittleEndian.PutUint64(rdata.Data[at:], uint64(g.a.Offset(l)))
			rdata.Relocs = append(rdata.Relocs, obj.Reloc{Off: at, Kind: obj.Abs64, Target: obj.Ref{Sec: text}})
		}
	}
}
