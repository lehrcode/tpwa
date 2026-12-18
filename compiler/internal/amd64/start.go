package amd64

import (
	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Linux (Etappe 55): Systemaufrufe und der Einsprung _start.

// Nummern der Systemaufrufe von Linux x86-64, die der Code selbst braucht.
const (
	sysMmap        = 9
	sysMprotect    = 10
	sysSigaltstack = 131
	sysExitGroup   = 231
)

// sigStackSize ist der Stapel der Signal-Handler (sigaltstack, Etappe 56):
// Meldung und Exit-Prozeduren nach einem Laufzeitfehler aus der Hardware
// laufen dort.
const sigStackSize = 64 << 10

// guardSize ist die Schutzseite unter dem eigenen Stapel.
const guardSize = 4096

// errorReserve liegt unter der Stapelgrenze aus {$M}: Nach Fehler 202
// laufen Exit-Prozeduren und Meldung dort ohne weitere Prüfung (unter
// Windows gibt es dafür SetThreadStackGuarantee).
const errorReserve = 64 << 10

// sysRegs sind die Register der Argumente eines Systemaufrufs (System V).
var sysRegs = [6]Reg{RDI, RSI, RDX, R10, R8, R9}

// hasSyscall meldet, ob fn einen Systemaufruf oder einen Aufruf mit
// System-V-Konvention (cdecl unter Linux) enthält: Beide brauchen rdi und
// rsi, die in der internen Konvention gesichert sind.
func hasSyscall(fn *ir.Func) bool {
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			switch in := in.(type) {
			case ir.Syscall:
				return true
			case ir.CallIndirect:
				if in.Sig.Cdecl {
					return true
				}
			}
		}
	}
	return false
}

// toSysV legt die Argumente eines Aufrufs über eine cdecl-Prozedurvariable
// unter Linux von rcx, rdx, r8, r9 nach rdi, rsi, rdx, rcx um (System V wie
// sysvEntry; Etappe 56). Nur Ganzzahlen, höchstens vier.
func (g *gen) toSysV(vals []*val) {
	if len(vals) > 4 {
		g.unsupported("cdecl call with more than four arguments")
	}
	for _, v := range vals {
		if isFloat(v.vt) {
			g.unsupported("cdecl call with floating-point arguments")
		}
	}
	a := &g.a
	n := len(vals)
	if n > 0 {
		a.MovRR64(RDI, RCX)
	}
	if n > 1 {
		a.MovRR64(RSI, RDX)
	}
	if n > 2 {
		a.MovRR64(RDX, R8)
	}
	if n > 3 {
		a.MovRR64(RCX, R9)
	}
}

// syscall übersetzt ir.Syscall: Nummer nach rax, Argumente nach rdi, rsi,
// rdx, r10, r8, r9, dann syscall (verändert rcx und r11), Ergebnis aus rax.
// rdi und rsi gehören nicht zum Wertestapel; der Prolog einer Routine mit
// Systemaufruf sichert sie (layout), Registervariablen hat sie keine.
func (g *gen) syscall(in ir.Syscall) {
	a := &g.a
	es := append([]ir.Expr{in.Nr}, in.Args...)
	vals := make([]*val, len(es))
	for i, e := range es {
		vals[i] = g.eval(e)
		pin(vals[i])
	}
	// zuerst rdi und rsi, solange alle übrigen Werte noch stehen
	for i := 1; i < len(vals) && i <= 2; i++ {
		v, r := vals[i], sysRegs[i-1]
		switch v.loc {
		case lConst:
			g.movConst(r, v.c, ir.I64)
		case lMem:
			g.loadMem(r, v.mt, v.m)
		default:
			a.MovRR64(r, g.readReg(v, maskAll))
		}
		unpin(v)
		v.src = nil
		g.release(v)
		vals[i] = nil
	}
	for i, v := range vals {
		if v == nil {
			continue
		}
		r := RAX
		if i > 0 {
			r = sysRegs[i-1]
		}
		g.fix(v, r)
		pin(v)
	}
	g.clobber(bit(RCX)|bit(R11), false)
	a.Syscall()
	for _, v := range vals {
		if v != nil {
			unpin(v)
			v.src = nil
			g.release(v)
		}
	}
	if g.live() {
		panic("amd64: Register über einen Systemaufruf belegt")
	}
	g.forgetAll() // der Kern kann Speicher beschrieben haben (read)
	g.result(in.Dst, ir.I64)
}

// emitStart erzeugt den Einsprung _start: Stapelzeiger des Kernels (argc,
// argv, envp) nach _StartSP, eigenen Stapel per mmap anlegen und dorthin
// umschalten, dann das Hauptprogramm rufen. Es kehrt nie zurück (_Halt
// endet mit exit_group). Ohne Speicher für den Stapel endet das Programm
// mit Exit-Code 203.
//
// Aufbau von unten nach oben: Schutzseite (Adresse nach _StackGuard),
// errorReserve, der Stapel aus {$M} (auf Seiten gerundet), darüber der
// Signal-Stapel (sigaltstack, Etappe 56). Der liegt oberhalb der
// Stapelgrenze, damit die Prüfung im Prolog in Signal-Handlern nicht
// anschlägt.
func (g *gen) emitStart() Label {
	a := &g.a
	start, end := a.NewLabel(), a.NewLabel()
	a.Bind(start)
	g.markPC(0)
	if g.m.StartSP != nil {
		a.Store64(g.globalMem(g.m.StartSP), RSP)
	}
	top := alignUp(g.m.StackSize, 4096) + errorReserve + guardSize
	total := top + sigStackSize
	// mmap(nil, total, PROT_READ|PROT_WRITE, MAP_PRIVATE|MAP_ANONYMOUS|MAP_NORESERVE, -1, 0)
	a.AluRR32(XOR, RDI, RDI)
	a.MovRI64(RSI, total)
	a.MovRI32(RDX, 3)
	a.MovRI32(R10, 0x4022)
	a.MovRI64Sign(R8, -1)
	a.AluRR32(XOR, R9, R9)
	a.MovRI32(RAX, sysMmap)
	a.Syscall()
	fail := a.NewLabel()
	a.AluRI64(CMP, RAX, -4095)
	a.Jcc(CondAE, fail)
	a.MovRR64(RBX, RAX)
	if g.m.StackGuard != nil {
		a.Store64(g.globalMem(g.m.StackGuard), RBX)
	}
	// Schutzseite: mprotect(Anfang, guardSize, PROT_NONE)
	a.MovRR64(RDI, RBX)
	a.MovRI32(RSI, guardSize)
	a.AluRR32(XOR, RDX, RDX)
	a.MovRI32(RAX, sysMprotect)
	a.Syscall()
	// sigaltstack(&stack_t{ss_sp: Anfang+top, ss_flags: 0, ss_size}, nil)
	a.MovRI64(RAX, top)
	a.AluRR64(ADD, RAX, RBX)
	a.AluRI64(SUB, RSP, 24)
	a.Store64(At(RSP, 0), RAX)
	a.StoreI64(At(RSP, 8), 0)
	a.StoreI64(At(RSP, 16), sigStackSize)
	a.MovRR64(RDI, RSP)
	a.AluRR32(XOR, RSI, RSI)
	a.MovRI32(RAX, sysSigaltstack)
	a.Syscall()
	a.MovRI64(RSP, top)
	a.AluRR64(ADD, RSP, RBX)
	a.AluRR32(XOR, RBP, RBP)
	a.Call(g.funcs[g.m.Main])
	a.Ud2()
	a.Bind(fail)
	a.MovRI32(RDI, 203)
	a.MovRI32(RAX, sysExitGroup)
	a.Syscall()
	a.Ud2()
	a.Bind(end)
	g.syms = append(g.syms, symRange{name: "_start", start: start, end: end})
	return start
}

// sysvEntry liefert den Einsprung mit System-V-Konvention für die
// cdecl-Routine f (Etappe 56): Unter Linux ruft nur der Kern Code des
// Programms als prozeduralen Wert auf (Signal-Handler), mit Argumenten in
// rdi, rsi, rdx, rcx, r8, r9 und ohne Heimplätze. Bis zu sechs Argumente
// in Ganzzahlregistern; Gleitkomma geht nicht (Error 902).
func (g *gen) sysvEntry(f *ir.Func) Label {
	if l, ok := g.sysv[f]; ok {
		return l
	}
	n := 0
	for _, p := range f.Params {
		if p.Storage != ir.Indirect && isFloat(p.VT) {
			g.unsupportedAt(f, "cdecl with floating-point parameters")
		}
		n++
	}
	if n > 6 {
		g.unsupportedAt(f, "cdecl with more than six parameters")
	}
	if f.Result != nil && isFloat(f.Result.VT) {
		g.unsupportedAt(f, "cdecl with floating-point result")
	}
	l := g.a.NewLabel()
	g.sysv[f] = l
	g.sysvOrder = append(g.sysvOrder, f)
	return l
}

// emitSysV erzeugt die Einsprünge aus sysvEntry: Platz für vier Heimplätze
// und die Argumente 5 und 6 (rsp danach auf 16 ausgerichtet), Register in
// die Microsoft-Konvention umlegen, Routine rufen. Das Ergebnis steht in
// beiden Konventionen in rax; die Microsoft-Konvention sichert alle
// Register, die System V verlangt.
func (g *gen) emitSysV() {
	a := &g.a
	for _, f := range g.sysvOrder {
		start, end := g.sysv[f], a.NewLabel()
		a.Bind(start)
		g.markPC(0)
		a.AluRI64(SUB, RSP, 56)
		a.Store64(At(RSP, 32), R8)
		a.Store64(At(RSP, 40), R9)
		a.MovRR64(R9, RCX)
		a.MovRR64(R8, RDX)
		a.MovRR64(RDX, RSI)
		a.MovRR64(RCX, RDI)
		a.Call(g.funcs[f])
		a.AluRI64(ADD, RSP, 56)
		a.Ret()
		a.Bind(end)
		g.syms = append(g.syms, symRange{name: f.Name + "$sysv", start: start, end: end})
	}
}
