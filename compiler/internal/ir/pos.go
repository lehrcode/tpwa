package ir

import "fmt"

// Quelltextstellen für Laufzeitfehler (Etappe 33).
//
// Der Code merkt sich die Stelle als eine Nummer (SetPos), die in die
// Tabelle Module.Positions zeigt: Datei, Zeile und Routine. ir.Line ist nur
// noch eine Markierung „ab hier gilt diese Anweisung“ und erzeugt keinen
// Code; PlacePos setzt SetPos dort, wo eine Stelle gebraucht wird.

// SetPos merkt die Stelle Nummer ID (Module.Positions, ab 1) für
// Laufzeitfehler vor.
type SetPos struct{ ID int }

func (s SetPos) String() string { return fmt.Sprintf("setpos %d", s.ID) }

// RestorePos setzt eine mit GetPos gelesene Stelle wieder ein: in der
// Laufzeit nach dem Aufruf einer Routine des Programms, die eigene Stellen
// vorgemerkt hat (HeapError, Etappe 49). Nur unter wasip1, siehe GetPos.
type RestorePos struct{ Val Expr }

func (r RestorePos) String() string { return fmt.Sprintf("restorepos %s", r.Val) }

// PosEntry ist ein Eintrag der Stellentabelle.
type PosEntry struct {
	Pos  Pos
	Func *Func
}

type posKey struct {
	pos Pos
	fn  *Func
}

// PosID liefert die Nummer der Stelle pos in der Routine fn (ab 1) und legt
// sie beim ersten Mal an; die Reihenfolge des ersten Auftretens bestimmt
// die Nummern.
func (m *Module) PosID(pos Pos, fn *Func) int {
	if m.posIndex == nil {
		m.posIndex = map[posKey]int{}
	}
	k := posKey{pos, fn}
	if id, ok := m.posIndex[k]; ok {
		return id
	}
	m.Positions = append(m.Positions, PosEntry{Pos: pos, Func: fn})
	id := len(m.Positions)
	m.posIndex[k] = id
	return id
}

// PosOptions steuert PlacePos.
type PosOptions struct {
	// Optimize: Stellen nur, wo sie gebraucht werden (sonst an jeder
	// Anweisung und nach jedem Aufruf wie bis Etappe 32, -noopt).
	Optimize bool
	// HardwarePC: Das Ziel findet die Stelle eines Abbruchs der Hardware
	// (Speicherzugriff, Division, Stapelüberlauf beim Übergeben von
	// Argumenten) über die Code-Adresse in einer Tabelle (win32, Etappe 34).
	// Dafür bekommen jede Markierung (Line.ID) und jeder Blockanfang
	// (Block.PosID) die dort gewünschte Stelle. Mit Optimize brauchen solche
	// Befehle und der Aufruf einer eigenen Routine dann nur noch eine
	// vorgemerkte Stelle, wenn die gewünschte nicht eindeutig ist
	// (Zusammenfluss verschiedener Stellen): Dort steht 0 in der Tabelle, und
	// die Laufzeit nimmt die vorgemerkte.
	HardwarePC bool
	// InlineDiv64: Das Ziel dividiert auch mit 64 Bit im eigenen Code und
	// findet die Stelle eines Abbruchs dort wie bei 32 Bit über die
	// Code-Adresse (win64, Etappe 40). Ohne die Option läuft die
	// 64-Bit-Division über eine Hilfsroutine, die die vorgemerkte Stelle
	// braucht (win32).
	InlineDiv64 bool
}

// PosCaller ist Block.PosID vor der ersten Markierung einer Routine: Es
// gilt die Stelle des Aufrufers (Etappe 34).
const PosCaller = -1

// PlacePos vergibt die Stellennummern und setzt SetPos in alle Routinen
// außerhalb der Laufzeit (Etappe 33). keeps meldet, ob ein Aufruf der
// Laufzeitroutine f die vorgemerkte Stelle unverändert lässt
// (analysis.KeepsPos). Ohne opts.Optimize steht SetPos an jeder Anweisung
// und nach jedem Aufruf (wie bis Etappe 32, -noopt).
//
// Mit Optimize wird eine Stelle erst vor dem ersten Befehl gesetzt, der sie
// braucht (needsPos), und nur, wenn die gültige nicht schon stimmt. Die
// gewünschte Stelle ist die der letzten Markierung Line auf dem Weg dorthin;
// beim Eintritt in eine Routine gilt die des Aufrufers weiter. Treffen an
// einem Block Wege mit verschiedenen gewünschten Stellen zusammen und
// braucht er eine, bevor eine neue Markierung kommt, wird die Stelle am Ende
// der Vorgänger gesetzt (Schleifenköpfe tragen dafür eigene Markierungen,
// siehe Lowering).
func PlacePos(m *Module, keeps func(*Func) bool, opts PosOptions) {
	for _, fn := range m.Funcs {
		if fn.RTL || fn.Host != nil {
			continue
		}
		fn.PosID = m.PosID(fn.Pos, fn)
		if opts.Optimize {
			placeOpt(m, fn, keeps, opts)
		} else {
			placeAll(m, fn)
		}
		for _, b := range fn.Blocks {
			if t, ok := b.Term.(Trap); ok && !t.KeepPos {
				t.PosID = m.PosID(t.Pos, fn)
				b.Term = t
			}
		}
		if opts.HardwarePC {
			markPositions(m, fn)
		}
	}
}

// markPositions trägt die gewünschte Stelle an jeder Markierung (Line.ID)
// und jedem Blockanfang (Block.PosID) ein (HardwarePC, Etappe 34).
func markPositions(m *Module, fn *Func) {
	preds := predecessors(fn)
	in, out := map[*Block]want{}, map[*Block]want{}
	for changed := true; changed; {
		changed = false
		for _, b := range fn.Blocks {
			w := want{}
			if b == fn.Entry {
				w = want{kind: wantInherit}
			}
			for _, p := range preds[b] {
				w = meetWant(w, out[p])
			}
			in[b] = w
			if w.kind == wantNone {
				continue
			}
			for _, instr := range b.Instrs {
				if l, ok := instr.(Line); ok {
					w = want{kind: wantPos, pos: l.Pos}
				}
			}
			if w != out[b] {
				out[b] = w
				changed = true
			}
		}
	}
	for _, b := range fn.Blocks {
		switch w := in[b]; w.kind {
		case wantPos:
			b.PosID = m.PosID(w.pos, fn)
		case wantInherit:
			b.PosID = PosCaller
		default:
			b.PosID = 0
		}
		for i, instr := range b.Instrs {
			if l, ok := instr.(Line); ok {
				l.ID = m.PosID(l.Pos, fn)
				b.Instrs[i] = l
			}
		}
	}
}

// placeAll setzt die Stelle an jeder Anweisung und nach jedem Aufruf.
func placeAll(m *Module, fn *Func) {
	for _, b := range fn.Blocks {
		var out []Instr
		for _, in := range b.Instrs {
			out = append(out, in)
			switch in := in.(type) {
			case Line:
				out = append(out, SetPos{ID: m.PosID(in.Pos, fn)})
			case Call:
				out = append(out, SetPos{ID: m.PosID(in.Pos, fn)})
			case CallIndirect:
				out = append(out, SetPos{ID: m.PosID(in.Pos, fn)})
			case HostCall:
				out = append(out, SetPos{ID: m.PosID(in.Pos, fn)})
			}
		}
		b.Instrs = out
	}
}

// want ist die gewünschte Stelle im Datenfluss von placeOpt.
type want struct {
	kind wantKind
	pos  Pos
}

type wantKind int

const (
	wantNone     wantKind = iota // Block noch nicht erreicht
	wantInherit                  // Stelle des Aufrufers (Anfang der Routine)
	wantPos                      // pos
	wantConflict                 // verschiedene Stellen je nach Weg
)

func meetWant(a, b want) want {
	switch {
	case a.kind == wantNone:
		return b
	case b.kind == wantNone:
		return a
	case a == b:
		return a
	}
	return want{kind: wantConflict}
}

// posState ist der Zustand am Anfang bzw. Ende eines Blocks: die gewünschte
// Stelle und ob die vorgemerkte ihr entspricht.
type posState struct {
	w     want
	ok    bool
	known bool // erreicht
}

func meetState(a, b posState) posState {
	switch {
	case !a.known:
		return b
	case !b.known:
		return a
	}
	return posState{w: meetWant(a.w, b.w), ok: a.ok && b.ok, known: true}
}

// placeOpt setzt die Stelle nur, wo sie gebraucht wird (siehe PlacePos).
func placeOpt(m *Module, fn *Func, keeps func(*Func) bool, opts PosOptions) {
	preds := predecessors(fn)
	force := map[*Block]bool{} // am Ende des Blocks muss die Stelle stimmen
	for {
		in, out := placeFlow(fn, preds, force, keeps, opts)
		// Bedarf bei widersprüchlicher Stelle: am Ende der Vorgänger setzen
		added := false
		for _, b := range fn.Blocks {
			s, ok := in[b]
			if !ok || !s.known {
				continue
			}
			var conflict bool
			placeBlock(b, s, force[b], keeps, opts, func(st posState) { conflict = true }, nil)
			if !conflict {
				continue
			}
			for _, p := range preds[b] {
				if !force[p] {
					if ps := out[p]; ps.known && !ps.ok {
						force[p] = true
						added = true
					}
				}
			}
		}
		if !added {
			for _, b := range fn.Blocks {
				if s, ok := in[b]; ok && s.known {
					var outInstrs []Instr
					placeBlock(b, s, force[b], keeps, opts, nil, func(in Instr) { outInstrs = append(outInstrs, in) })
					b.Instrs = outInstrs
				}
			}
			for _, b := range fn.Blocks {
				for i, in := range b.Instrs {
					if sp, ok := in.(setPosPending); ok {
						b.Instrs[i] = SetPos{ID: m.PosID(sp.pos, fn)}
					}
				}
			}
			return
		}
	}
}

// setPosPending ist SetPos vor der Vergabe der Nummer (placeOpt).
type setPosPending struct{ pos Pos }

func (s setPosPending) String() string { return fmt.Sprintf("setpos %d:%d", s.pos.File, s.pos.Line) }

// placeFlow berechnet den Zustand am Anfang und Ende jedes erreichbaren
// Blocks (Vorwärts-Datenfluss bis zum Fixpunkt).
func placeFlow(fn *Func, preds map[*Block][]*Block, force map[*Block]bool, keeps func(*Func) bool, opts PosOptions) (in, out map[*Block]posState) {
	in, out = map[*Block]posState{}, map[*Block]posState{}
	in[fn.Entry] = posState{w: want{kind: wantInherit}, ok: true, known: true}
	for changed := true; changed; {
		changed = false
		for _, b := range fn.Blocks {
			s := in[b]
			if b != fn.Entry {
				s = posState{}
				for _, p := range preds[b] {
					s = meetState(s, out[p])
				}
				in[b] = s
			}
			if !s.known {
				continue
			}
			o := placeBlock(b, s, force[b], keeps, opts, nil, nil)
			if o != out[b] {
				out[b] = o
				changed = true
			}
		}
	}
	return in, out
}

// placeBlock geht die Befehle von b ab dem Zustand s durch und liefert den
// Zustand am Ende. conflict wird für einen Bedarf bei widersprüchlicher
// Stelle aufgerufen, emit (falls gesetzt) bekommt die Befehle mit SetPos.
func placeBlock(b *Block, s posState, force bool, keeps func(*Func) bool, opts PosOptions, conflict func(posState), emit func(Instr)) posState {
	put := func(in Instr) {
		if emit != nil {
			emit(in)
		}
	}
	need := func(n posNeed) {
		if s.ok || n == needNone || n == needOnConflict && s.w.kind != wantConflict {
			return
		}
		switch s.w.kind {
		case wantPos:
			put(setPosPending{pos: s.w.pos})
			s.ok = true
		case wantConflict:
			if conflict != nil {
				conflict(s)
			}
		}
	}
	for _, in := range b.Instrs {
		switch in := in.(type) {
		case Line:
			put(in)
			if s.w.kind != wantPos || s.w.pos != in.Pos {
				s.w = want{kind: wantPos, pos: in.Pos}
				s.ok = false
			}
			continue
		case SetPos, setPosPending:
			continue // aus einem früheren Durchlauf (nicht erwartet)
		}
		n, clobber := posEffect(in, keeps, opts)
		need(n)
		put(in)
		if clobber {
			s.ok = false
		}
	}
	switch t := b.Term.(type) {
	case Branch:
		need(exprPosNeed(t.Cond, opts))
	case Switch:
		need(exprPosNeed(t.Sel, opts))
	}
	if force {
		need(needAlways)
	}
	return s
}

// posNeed sagt, wann ein Befehl eine vorgemerkte Stelle braucht.
type posNeed int

const (
	needNone       posNeed = iota
	needOnConflict         // nur ohne eindeutige gewünschte Stelle (HardwarePC)
	needAlways
)

// posEffect meldet, ob in eine vorgemerkte Stelle braucht und ob sie danach
// nicht mehr gilt (der Aufgerufene kann eine eigene vorgemerkt haben).
func posEffect(in Instr, keeps func(*Func) bool, opts PosOptions) (posNeed, bool) {
	switch in := in.(type) {
	case Call:
		// Auch eigene Routinen: Ein Stapelüberlauf beim Aufruf (WASM-
		// Aufrufstapel, Guard-Page unter win32) meldet die Stelle des Aufrufs.
		// Mit HardwarePC findet das Ziel sie über die Code-Adresse.
		clobber := !in.Fn.RTL || !keeps(in.Fn)
		if opts.HardwarePC && !in.Fn.RTL {
			return needOnConflict, clobber
		}
		return needAlways, clobber
	case CallIndirect:
		return needAlways, true
	case HostCall:
		return needAlways, !in.Fn.Quiet
	}
	return instrPosNeed(in, opts), false
}

// instrPosNeed: Bedarf eines Befehls ohne Aufruf (siehe exprPosNeed).
func instrPosNeed(in Instr, opts PosOptions) posNeed {
	var es []Expr
	switch in := in.(type) {
	case Set:
		es = []Expr{in.Val}
	case Store:
		es = []Expr{in.Addr, in.Val}
	case Copy:
		es = []Expr{in.Dst, in.Src, in.N}
	case Fill:
		es = []Expr{in.Dst, in.Val, in.N}
	case SetOp:
		es = []Expr{in.Dst, in.A, in.B}
	case Grow:
		es = []Expr{in.Pages}
	default:
		return needNone
	}
	if !instrNeedsPos(in) {
		return needNone
	}
	if opts.HardwarePC {
		for _, e := range es {
			if needsRtPos(e, opts.InlineDiv64) {
				return needAlways
			}
		}
		return needOnConflict
	}
	return needAlways
}

// exprPosNeed ist der Bedarf der Auswertung von e: Abbrüche der Hardware
// findet das Ziel mit HardwarePC über die Code-Adresse, ebenso die eigenen
// Abbrüche, die der Codegenerator dafür erzeugt (Überlauf bei div, Fehler
// 207 bei Gleitkomma → Ganzzahl); nur Int64-Division läuft unter win32 über
// eine Hilfsroutine, die die vorgemerkte Stelle braucht.
func exprPosNeed(e Expr, opts PosOptions) posNeed {
	switch {
	case !exprNeedsPos(e):
		return needNone
	case opts.HardwarePC && !needsRtPos(e, opts.InlineDiv64):
		return needOnConflict
	}
	return needAlways
}

// needsRtPos meldet, ob e auch mit HardwarePC eine vorgemerkte Stelle
// braucht: Int64-Division über eine Hilfsroutine (ohne inlineDiv64), wenn
// sie abbrechen kann.
func needsRtPos(e Expr, inlineDiv64 bool) bool {
	switch e := e.(type) {
	case Load:
		return needsRtPos(e.Addr, inlineDiv64)
	case Bin:
		switch e.Op {
		case DivL, RemL, DivUL, RemUL:
			if !inlineDiv64 && !safeDivisor(e.Op, e.Y) {
				return true
			}
		}
		return needsRtPos(e.X, inlineDiv64) || needsRtPos(e.Y, inlineDiv64)
	case Un:
		return needsRtPos(e.X, inlineDiv64)
	case SetCmp:
		return needsRtPos(e.A, inlineDiv64) || needsRtPos(e.B, inlineDiv64)
	}
	return false
}

// safeDivisor meldet, ob die Division op durch y nie abbricht (Etappe 40):
// y ist eine Konstante ungleich 0, mit Vorzeichen zudem ungleich −1
// (Low(…) div -1 läuft über).
func safeDivisor(op Op, y Expr) bool {
	var c int64
	switch y := y.(type) {
	case IntConst:
		c = int64(y.V)
	case Int64Const:
		c = y.V
	default:
		return false
	}
	switch op {
	case DivI, RemI, DivL, RemL:
		return c != 0 && c != -1
	}
	return c != 0
}

// instrNeedsPos meldet, ob ein Befehl ohne Aufruf von der Hardware
// abgebrochen werden kann: Speicherzugriff über eine berechnete Adresse,
// ganzzahlige Division, Gleitkomma → Ganzzahl.
func instrNeedsPos(in Instr) bool {
	switch in := in.(type) {
	case Set:
		return exprNeedsPos(in.Val)
	case Store:
		return !safeAddr(in.Addr) || exprNeedsPos(in.Addr) || exprNeedsPos(in.Val)
	case Copy:
		return !safeAddr(in.Dst) || !safeAddr(in.Src) || exprNeedsPos(in.Dst) || exprNeedsPos(in.Src) || exprNeedsPos(in.N)
	case Fill:
		return !safeAddr(in.Dst) || exprNeedsPos(in.Dst) || exprNeedsPos(in.Val) || exprNeedsPos(in.N)
	case SetOp:
		return !safeAddr(in.Dst) || !safeAddr(in.A) || !safeAddr(in.B) ||
			exprNeedsPos(in.Dst) || exprNeedsPos(in.A) || exprNeedsPos(in.B)
	case Grow:
		return exprNeedsPos(in.Pages)
	}
	return false
}

// exprNeedsPos meldet, ob die Auswertung von e abbrechen kann.
func exprNeedsPos(e Expr) bool {
	switch e := e.(type) {
	case Load:
		return !safeAddr(e.Addr) || exprNeedsPos(e.Addr)
	case Bin:
		switch e.Op {
		case DivI, RemI, DivU, RemU, DivL, RemL, DivUL, RemUL:
			if !safeDivisor(e.Op, e.Y) {
				return true
			}
		}
		return exprNeedsPos(e.X) || exprNeedsPos(e.Y)
	case Un:
		switch e.Op {
		case FToInt, FToL, FToIntL:
			return true
		}
		return exprNeedsPos(e.X)
	case SetCmp:
		return !safeAddr(e.A) || !safeAddr(e.B) || exprNeedsPos(e.A) || exprNeedsPos(e.B)
	}
	return false
}

// safeAddr meldet, ob eine Adresse sicher gültig ist: eine Variable in
// Frame oder Datensegment, eine feste Adresse, jeweils mit festem Versatz.
func safeAddr(e Expr) bool {
	switch e := e.(type) {
	case Addr, FrameBase, IntConst, Int64Const:
		return true
	case Bin:
		if e.Op == AddI || e.Op == AddL {
			switch {
			case isConst(e.Y):
				return safeAddr(e.X)
			case isConst(e.X):
				return safeAddr(e.Y)
			}
		}
	}
	return false
}

func isConst(e Expr) bool {
	switch e.(type) {
	case IntConst, Int64Const:
		return true
	}
	return false
}

// predecessors liefert die Vorgänger jedes Blocks.
func predecessors(fn *Func) map[*Block][]*Block {
	preds := map[*Block][]*Block{}
	for _, b := range fn.Blocks {
		for _, s := range b.Succs() {
			preds[s] = append(preds[s], b)
		}
	}
	return preds
}
