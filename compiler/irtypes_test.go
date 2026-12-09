package compiler

import (
	"fmt"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// irTypeErrors sucht in m Aufrufe und Zuweisungen, deren Werttypen nicht
// zusammenpassen (Argument gegen Parameter, Ergebnis gegen Ziel, Wert gegen
// Variable). Unter Layout64 zeigt das 32-Bit-Werte an Integer-Parametern
// der Laufzeit (Etappe 35).
func irTypeErrors(m *ir.Module) []string {
	var errs []string
	paramVT := func(fn *ir.Func, p *ir.Var) ir.ValType {
		if p.Storage == ir.Indirect {
			return m.AddrVT
		}
		// Unter Windows (m.ErrorTrap != nil) übergeben Aufrufe von stdcall/cdecl
		// Single als f32 und Comp als i64 (ir.toBoundary).
		if m.ErrorTrap != nil && fn.Conv != types.ConvDefault {
			switch p.Mem {
			case ir.MemF32:
				return ir.F32
			case ir.MemComp:
				return ir.I64
			}
		}
		return p.VT
	}
	for _, f := range m.Funcs {
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				switch in := in.(type) {
				case ir.Call:
					if len(in.Args) != len(in.Fn.Params) {
						errs = append(errs, fmt.Sprintf("%s: Aufruf %s mit %d statt %d Argumenten", f.Name, in.Fn.Name, len(in.Args), len(in.Fn.Params)))
						continue
					}
					for i, a := range in.Args {
						if a.VT() != paramVT(in.Fn, in.Fn.Params[i]) {
							errs = append(errs, fmt.Sprintf("%s: Aufruf %s, Argument %d (%s) ist %v statt %v", f.Name, in.Fn.Name, i, in.Fn.Params[i].Name, a.VT(), paramVT(in.Fn, in.Fn.Params[i])))
						}
					}
					if in.Dst != nil && in.Fn.Result != nil && in.Dst.Scalar && in.Fn.Result.Scalar && in.Dst.VT != in.Fn.Result.VT {
						errs = append(errs, fmt.Sprintf("%s: Ergebnis von %s ist %v, Ziel %s %v", f.Name, in.Fn.Name, in.Fn.Result.VT, in.Dst.Name, in.Dst.VT))
					}
				case ir.Set:
					if in.Var.Scalar && in.Val.VT() != in.Var.VT {
						errs = append(errs, fmt.Sprintf("%s: %s (%v) := %v", f.Name, in.Var.Name, in.Var.VT, in.Val.VT()))
					}
				}
			}
		}
	}
	return errs
}
