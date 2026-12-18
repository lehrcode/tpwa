package x86

import (
	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// Linux (Etappe 57): Systemaufrufe über int 0x80 und der Einsprung _start
// für linux32, wie amd64/start.go für linux64.

// Nummern der Systemaufrufe von Linux i386, die der Code selbst braucht.
const (
	sysMprotect    = 125
	sysSigaltstack = 186
	sysMmap2       = 192
	sysExitGroup   = 252
)

// sigStackSize ist der Stapel der Signal-Handler (sigaltstack): Meldung
// und Exit-Prozeduren nach einem Laufzeitfehler aus der Hardware laufen
// dort.
const sigStackSize = 64 << 10

// guardSize ist die Schutzseite unter dem eigenen Stapel.
const guardSize = 4096

// errorReserve liegt unter der Stapelgrenze aus {$M}: Nach Fehler 202
// laufen Exit-Prozeduren und Meldung dort ohne weitere Prüfung.
const errorReserve = 64 << 10

// sysRegs sind die Register von Nummer und Argumenten eines Systemaufrufs
// (int 0x80).
var sysRegs = [7]Reg{EAX, EBX, ECX, EDX, ESI, EDI, EBP}

// syscall übersetzt ir.Syscall: Nummer nach eax, Argumente nach ebx, ecx,
// edx, esi, edi, ebp, dann int 0x80, Ergebnis aus eax. ebx, esi und edi
// können Registervariablen tragen, ebp ist der Frame-Zeiger: Darum kommen
// alle Werte zuerst auf den Stapel, dann werden die Register gesichert,
// geladen (ebp zuletzt, danach gilt kein Versatz zu ebp mehr) und nach dem
// Aufruf wiederhergestellt. Der Kern verändert nur eax.
func (g *gen) syscall(in ir.Syscall) {
	a := &g.a
	es := append([]ir.Expr{in.Nr}, in.Args...)
	if len(es) > len(sysRegs) {
		g.unsupported("_Syscall with more than six arguments")
	}
	n := g.pushArgs(es) // es[0] (Nummer) liegt an [esp]
	if g.live() {
		panic("x86: Register über einen Systemaufruf belegt")
	}
	var keep []Reg
	for _, r := range sysRegs[1:len(es)] {
		if r != ECX && r != EDX {
			keep = append(keep, r)
			a.PushR(r)
		}
	}
	base := int32(4 * len(keep))
	for i, r := range sysRegs[:len(es)] {
		a.Load(r, At(ESP, base+4*int32(i)))
	}
	a.Int80()
	for i := len(keep) - 1; i >= 0; i-- {
		a.PopR(keep[i])
	}
	a.AluRI(ADD, ESP, n)
	g.forgetAll() // der Kern kann Speicher beschrieben haben (read)
	g.result(in.Dst, ir.I32, true)
}

// emitStart erzeugt den Einsprung _start: Stapelzeiger des Kernels (argc,
// argv, envp) nach _StartSP, eigenen Stapel per mmap2 anlegen und dorthin
// umschalten, dann das Hauptprogramm rufen. Es kehrt nie zurück (_Halt
// endet mit exit_group). Ohne Speicher für den Stapel endet das Programm
// mit Exit-Code 203. Aufbau wie unter linux64: Schutzseite (Adresse nach
// _StackGuard), errorReserve, der Stapel aus {$M}, darüber der
// Signal-Stapel.
func (g *gen) emitStart() Label {
	a := &g.a
	start, end := a.NewLabel(), a.NewLabel()
	a.Bind(start)
	g.markPC(0)
	if g.m.StartSP != nil {
		a.Store(Abs(int32(g.m.StartSP.Offset)), ESP)
	}
	top := int32(alignUp(g.m.StackSize, 4096) + errorReserve + guardSize)
	// mmap2(nil, total, PROT_READ|PROT_WRITE, MAP_PRIVATE|MAP_ANONYMOUS|MAP_NORESERVE, -1, 0)
	a.AluRR(XOR, EBX, EBX)
	a.MovRI(ECX, top+sigStackSize)
	a.MovRI(EDX, 3)
	a.MovRI(ESI, 0x4022)
	a.MovRI(EDI, -1)
	a.AluRR(XOR, EBP, EBP)
	a.MovRI(EAX, sysMmap2)
	a.Int80()
	fail := a.NewLabel()
	a.AluRI(CMP, EAX, -4095)
	a.Jcc(CondAE, fail)
	a.MovRR(EDI, EAX)
	if g.m.StackGuard != nil {
		a.Store(Abs(int32(g.m.StackGuard.Offset)), EDI)
	}
	// Schutzseite: mprotect(Anfang, guardSize, PROT_NONE)
	a.MovRR(EBX, EDI)
	a.MovRI(ECX, guardSize)
	a.AluRR(XOR, EDX, EDX)
	a.MovRI(EAX, sysMprotect)
	a.Int80()
	// sigaltstack(&stack_t{ss_sp: Anfang+top, ss_flags: 0, ss_size}, nil)
	a.Lea(EAX, At(EDI, top))
	a.AluRI(SUB, ESP, 12)
	a.Store(At(ESP, 0), EAX)
	a.StoreI(At(ESP, 4), 0)
	a.StoreI(At(ESP, 8), sigStackSize)
	a.MovRR(EBX, ESP)
	a.AluRR(XOR, ECX, ECX)
	a.MovRI(EAX, sysSigaltstack)
	a.Int80()
	a.Lea(ESP, At(EDI, top))
	a.AluRR(XOR, EBP, EBP)
	a.Call(g.funcs[g.m.Main])
	a.Ud2()
	a.Bind(fail)
	a.MovRI(EBX, 203)
	a.MovRI(EAX, sysExitGroup)
	a.Int80()
	a.Ud2()
	a.Bind(end)
	g.syms = append(g.syms, symRange{name: "_start", start: start, end: end})
	return start
}
