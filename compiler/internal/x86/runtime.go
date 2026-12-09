package x86

// Hilfsroutinen des Codegenerators in Maschinencode; erzeugt werden nur die
// benutzten. Sie erhalten ebx, esi, edi und ebp, wenn nicht anders
// angegeben.

// helper liefert die Marke einer Hilfsroutine und merkt sie vor.
func (g *gen) helper(name string) Label {
	l, ok := g.helpers[name]
	if !ok {
		l = g.a.NewLabel()
		g.helpers[name] = l
		g.helperUse = append(g.helperUse, name)
	}
	return l
}

func (g *gen) emitHelpers() {
	for _, name := range g.helperUse {
		g.a.Bind(g.helpers[name])
		if name == "$memmove" {
			g.markPC(pcCallerESP) // Abbruch beim Kopieren: Stelle des Aufrufers
		} else {
			g.markPC(0)
		}
		switch name {
		case "$memmove":
			g.emitMemmove()
		case "$mul64":
			g.emitMul64()
		case "$div64":
			g.emitDivMod64(false, true)
		case "$rem64":
			g.emitDivMod64(true, true)
		case "$divu64":
			g.emitDivMod64(false, false)
		case "$remu64":
			g.emitDivMod64(true, false)
		case "$ftrunc":
			g.emitFTrunc()
		default:
			panic("x86: unbekannte Hilfsroutine " + name)
		}
	}
}

// emitMemmove kopiert ecx Bytes von esi nach edi, auch bei Überlappung (wie
// memory.copy). Verändert eax, ecx, esi, edi.
func (g *gen) emitMemmove() {
	a := &g.a
	fwd := a.NewLabel()
	a.AluRR(CMP, EDI, ESI)
	a.Jcc(CondBE, fwd) // Ziel vor der Quelle: vorwärts
	a.MovRR(EAX, ESI)
	a.AluRR(ADD, EAX, ECX)
	a.AluRR(CMP, EDI, EAX)
	a.Jcc(CondAE, fwd) // Ziel hinter dem Ende der Quelle: vorwärts
	a.AluRR(ADD, ESI, ECX)
	a.AluRI(SUB, ESI, 1)
	a.AluRR(ADD, EDI, ECX)
	a.AluRI(SUB, EDI, 1)
	a.Std()
	a.RepMovsb()
	a.Cld()
	a.Ret(0)
	a.Bind(fwd)
	a.RepMovsb()
	a.Ret(0)
}

// emitMul64: x * y (untere 64 Bit) für Argumente x, y auf dem Stack
// ([esp+4] x, [esp+12] y), Ergebnis edx:eax. Verändert eax, ecx, edx.
func (g *gen) emitMul64() {
	a := &g.a
	a.Load(EAX, At(ESP, 8))    // x.hi
	a.ImulRM(EAX, At(ESP, 12)) // * y.lo
	a.Load(ECX, At(ESP, 16))   // y.hi
	a.ImulRM(ECX, At(ESP, 4))  // * x.lo
	a.AluRR(ADD, ECX, EAX)
	a.Load(EAX, At(ESP, 4))
	a.MulM(At(ESP, 12)) // edx:eax = x.lo * y.lo
	a.AluRR(ADD, EDX, ECX)
	a.Ret(16)
}

// neg64 negiert hi:lo.
func (g *gen) neg64(lo, hi Reg) {
	g.a.Neg(lo)
	g.a.AluRI(ADC, hi, 0)
	g.a.Neg(hi)
}

// emitDivMod64: x div y bzw. x mod y mit Vorzeichen (signed) oder ohne
// (QWord, Etappe 35) für Argumente wie bei $mul64 (y <> 0 prüft die IR),
// Ergebnis edx:eax. Die Beträge werden bitweise dividiert (Schieben und
// Abziehen); der Rest hat das Vorzeichen von x. MinInt64 div -1 ist
// Laufzeitfehler 207 wie unter wasip1. Verändert eax, ecx, edx.
func (g *gen) emitDivMod64(rem, signed bool) {
	a := &g.a
	a.PushR(EBP)
	a.PushR(EBX)
	a.PushR(ESI)
	a.PushR(EDI)
	const args = 20
	a.Load(EAX, At(ESP, args))    // n = x
	a.Load(EDX, At(ESP, args+4))  //
	a.Load(EBX, At(ESP, args+8))  // d = y (ecx:ebx)
	a.Load(ECX, At(ESP, args+12)) //
	if signed {
		// Vorzeichen des Ergebnisses in ebp
		a.MovRR(EBP, EDX)
		if !rem {
			a.AluRR(XOR, EBP, ECX)
		}
		posN, posD := a.NewLabel(), a.NewLabel()
		a.Test(EDX, EDX)
		a.Jcc(CondNS, posN)
		g.neg64(EAX, EDX)
		a.Bind(posN)
		a.Test(ECX, ECX)
		a.Jcc(CondNS, posD)
		g.neg64(EBX, ECX)
		a.Bind(posD)
	}
	// ohne Vorzeichen: Quotient in edx:eax, Rest in edi:esi
	a.AluRR(XOR, ESI, ESI)
	a.AluRR(XOR, EDI, EDI)
	a.PushR(EBP)
	a.MovRI(EBP, 64)
	loop, sub, skip := a.NewLabel(), a.NewLabel(), a.NewLabel()
	a.Bind(loop)
	a.ShiftRI(SHL, EAX, 1)
	a.ShiftRI(RCL, EDX, 1)
	a.ShiftRI(RCL, ESI, 1)
	a.ShiftRI(RCL, EDI, 1)
	a.AluRR(CMP, EDI, ECX)
	a.Jcc(CondB, skip)
	a.Jcc(CondA, sub)
	a.AluRR(CMP, ESI, EBX)
	a.Jcc(CondB, skip)
	a.Bind(sub)
	a.AluRR(SUB, ESI, EBX)
	a.AluRR(SBB, EDI, ECX)
	a.AluRI(OR, EAX, 1)
	a.Bind(skip)
	a.AluRI(SUB, EBP, 1)
	a.Jcc(CondNE, loop)
	a.PopR(EBP)
	if rem {
		a.MovRR(EAX, ESI)
		a.MovRR(EDX, EDI)
	}
	if !signed {
		a.PopR(EDI)
		a.PopR(ESI)
		a.PopR(EBX)
		a.PopR(EBP)
		a.Ret(16)
		return
	}
	neg, done := a.NewLabel(), a.NewLabel()
	a.Test(EBP, EBP)
	a.Jcc(CondS, neg)
	if !rem {
		ok := a.NewLabel()
		a.Test(EDX, EDX)
		a.Jcc(CondNS, ok)
		g.exitWith(207) // MinInt64 div -1
		a.Bind(ok)
	}
	a.Jmp(done)
	a.Bind(neg)
	g.neg64(EAX, EDX)
	a.Bind(done)
	a.PopR(EDI)
	a.PopR(ESI)
	a.PopR(EBX)
	a.PopR(EBP)
	a.Ret(16)
}

// emitFTrunc schneidet xmm0 zur Null hin ab (f64.trunc) über x87 mit dem
// Rundungsmodus „abschneiden“. Verändert nur xmm0.
func (g *gen) emitFTrunc() {
	a := &g.a
	a.AluRI(SUB, ESP, 12)
	a.SseRM(MOVSDst, uint8(XMM0), At(ESP, 0))
	a.X87M(FNSTCW, At(ESP, 8))
	a.PushR(EAX)
	a.Movzx16(EAX, At(ESP, 12))
	a.AluRI(OR, EAX, 0x0C00)
	a.Store16(At(ESP, 14), EAX)
	a.PopR(EAX)
	a.X87M(FLDCW, At(ESP, 10))
	a.X87M(FLD64, At(ESP, 0))
	a.Frndint()
	a.X87M(FSTP64, At(ESP, 0))
	a.X87M(FLDCW, At(ESP, 8))
	a.SseRM(MOVSD, uint8(XMM0), At(ESP, 0))
	a.AluRI(ADD, ESP, 12)
	a.Ret(0)
}
