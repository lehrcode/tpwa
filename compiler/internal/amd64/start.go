package amd64

import (
	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Linux (Etappe 55): Systemaufrufe und der Einsprung _start.

// Nummern der Systemaufrufe von Linux x86-64, die der Code selbst braucht.
const (
	sysMmap      = 9
	sysMprotect  = 10
	sysExitGroup = 231
)

// guardSize ist die Schutzseite unter dem eigenen Stapel.
const guardSize = 4096

// errorReserve liegt unter der Stapelgrenze aus {$M}: Nach Fehler 202
// laufen Exit-Prozeduren und Meldung dort ohne weitere Prüfung (unter
// Windows gibt es dafür SetThreadStackGuarantee).
const errorReserve = 64 << 10

// sysRegs sind die Register der Argumente eines Systemaufrufs (System V).
var sysRegs = [6]Reg{RDI, RSI, RDX, R10, R8, R9}

// hasSyscall meldet, ob fn einen Systemaufruf enthält.
func hasSyscall(fn *ir.Func) bool {
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if _, ok := in.(ir.Syscall); ok {
				return true
			}
		}
	}
	return false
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
// argv, envp) nach _StartSP, eigenen Stapel in der Größe aus {$M} (auf
// Seiten gerundet) samt errorReserve mit einer Schutzseite darunter per
// mmap anlegen und
// dorthin umschalten, dann das Hauptprogramm rufen. Es kehrt nie zurück
// (_Halt endet mit exit_group). Ohne Speicher für den Stapel endet das
// Programm mit Exit-Code 203.
func (g *gen) emitStart() Label {
	a := &g.a
	start, end := a.NewLabel(), a.NewLabel()
	a.Bind(start)
	g.markPC(0)
	if g.m.StartSP != nil {
		a.Store64(g.globalMem(g.m.StartSP), RSP)
	}
	total := alignUp(g.m.StackSize, 4096) + errorReserve + guardSize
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
	// Schutzseite: mprotect(Anfang, guardSize, PROT_NONE)
	a.MovRR64(RDI, RAX)
	a.MovRI32(RSI, guardSize)
	a.AluRR32(XOR, RDX, RDX)
	a.MovRI32(RAX, sysMprotect)
	a.Syscall()
	a.MovRI64(RSP, total)
	a.AluRR64(ADD, RSP, RDI)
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
