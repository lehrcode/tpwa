package x86

import (
	"encoding/binary"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/compiler/internal/obj"
)

// Sprungtabellen für case (Etappe 45): Ein ir.Switch prüft den Selektor
// gegen die Spanne der Marken und springt über eine Tabelle von
// Code-Adressen in .rdata (4 Byte je Eintrag).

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
	v := g.eval(t.Sel)
	var r Reg
	switch {
	case t.Sel.VT() == ir.I64:
		g.toReg64(v, maskAll)
		r = v.r
		if t.Lo != 0 {
			a.AluRI(SUB, v.r, int32(t.Lo))
			a.AluRI(SBB, v.hi, int32(t.Lo>>32))
		}
		a.Test(v.hi, v.hi)
		a.Jcc(CondNE, def)
	case t.Lo == 0:
		r = g.readReg(v, maskAll)
	default:
		r = g.toReg(v, maskAll)
		a.AluRI(SUB, r, int32(t.Lo))
	}
	a.AluRI(CMP, r, int32(len(t.Targets)-1))
	a.Jcc(CondA, def)
	a.JmpM(g.jumpTable(t, labels).WithIndex(r, 4))
	g.release(v)
}

// jumpTable legt die Tabelle von t in .rdata an und liefert ihre Adresse;
// den Inhalt trägt fillTables ein, wenn die Lage des Codes feststeht.
func (g *gen) jumpTable(t ir.Switch, labels map[*ir.Block]Label) Mem {
	for len(g.pool)%4 != 0 {
		g.pool = append(g.pool, 0)
	}
	jt := jumpTable{off: int32(len(g.pool)), targets: make([]Label, len(t.Targets))}
	for i, b := range t.Targets {
		jt.targets[i] = labels[b]
	}
	g.pool = append(g.pool, make([]byte, 4*len(jt.targets))...)
	g.jumpTables = append(g.jumpTables, jt)
	return SymAt(rdataSym, jt.off)
}

// fillTables trägt die Code-Adressen in die Sprungtabellen ein (nach
// Finish).
func (g *gen) fillTables(text, rdata *obj.Section) {
	for _, jt := range g.jumpTables {
		for i, l := range jt.targets {
			at := int64(jt.off) + 4*int64(i)
			binary.LittleEndian.PutUint32(rdata.Data[at:], uint32(g.a.Offset(l)))
			rdata.Relocs = append(rdata.Relocs, obj.Reloc{Off: at, Kind: obj.Abs32, Target: obj.Ref{Sec: text}})
		}
	}
}
