package amd64

// Hilfsroutinen des Codegenerators in Maschinencode; erzeugt werden nur die
// benutzten. Sie sind Blattroutinen ohne Frame und ohne Stackzugriff: rsi
// und rdi sichern sie in r10 und r11 statt auf dem Stack, damit bei einem
// Abbruch die Rücksprungadresse an [rsp] steht (Tabelle der Code-Adressen,
// Eintrag -2); ihr Eintrag in .pdata hat keine Unwind-Codes.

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
	a := &g.a
	for _, name := range g.helperUse {
		start, end := g.helpers[name], a.NewLabel()
		a.Bind(start)
		g.markPC(pcCallerRSP) // Abbruch beim Kopieren: Stelle des Aufrufers
		switch name {
		case "$memmove":
			g.emitMemmove()
		case "$memset":
			g.emitMemset()
		default:
			panic("amd64: unbekannte Hilfsroutine " + name)
		}
		a.Bind(end)
		g.syms = append(g.syms, symRange{name: name, start: start, end: end})
		// Eintrag ohne Unwind-Codes, damit .pdata lückenlos bleibt
		g.unwinds = append(g.unwinds, funcUnwind{start: start, end: end})
	}
}

// emitMemmove kopiert r8 Bytes von rdx nach rcx, auch bei Überlappung (wie
// memory.copy). Verändert rax, rcx, rdx, r8, r10, r11.
func (g *gen) emitMemmove() {
	a := &g.a
	done, fwd := a.NewLabel(), a.NewLabel()
	a.MovRR64(R10, RSI)
	a.MovRR64(R11, RDI)
	a.MovRR64(RDI, RCX)
	a.MovRR64(RSI, RDX)
	a.MovRR64(RCX, R8)
	a.AluRR64(CMP, RDI, RSI)
	a.Jcc(CondBE, fwd) // Ziel vor der Quelle: vorwärts
	a.Lea(RAX, At(RSI, 0).WithIndex(RCX, 1))
	a.AluRR64(CMP, RDI, RAX)
	a.Jcc(CondAE, fwd) // Ziel hinter dem Ende der Quelle: vorwärts
	a.Lea(RSI, At(RSI, -1).WithIndex(RCX, 1))
	a.Lea(RDI, At(RDI, -1).WithIndex(RCX, 1))
	a.Std()
	a.RepMovsb()
	a.Cld()
	a.Jmp(done)
	a.Bind(fwd)
	a.RepMovsb()
	a.Bind(done)
	a.MovRR64(RSI, R10)
	a.MovRR64(RDI, R11)
	a.Ret()
}

// emitMemset füllt r8 Bytes ab rcx mit dem Byte dl (wie memory.fill).
// Verändert rax, rcx, r8, r11.
func (g *gen) emitMemset() {
	a := &g.a
	a.MovRR64(R11, RDI)
	a.MovRR64(RDI, RCX)
	a.MovRR32(RAX, RDX)
	a.MovRR64(RCX, R8)
	a.RepStosb()
	a.MovRR64(RDI, R11)
	a.Ret()
}
