package lexer

import (
	"errors"
	"io/fs"
	"math"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/lehrcode/tpwa/compiler/internal/source"
)

// maxIncludeDepth begrenzt die Verschachtelung von {$I}-Dateien (fängt auch
// rekursive Includes ab).
const maxIncludeDepth = 16

// ctrlZ beendet wie unter DOS eine Quelldatei.
const ctrlZ = 0x1A

type fileState struct {
	f         *source.File
	off       int
	line      int
	lineStart int
	// zuletzt berechnete Spalte: Offset und Spalte in der Zeile ab colLine;
	// posAt zählt von dort weiter statt ab Zeilenanfang (sonst wäre eine
	// lange Zeile quadratisch teuer)
	colLine, colOff, col int
}

func (s *fileState) eof() bool {
	return s.off >= len(s.f.Data) || s.f.Data[s.off] == ctrlZ
}

func (s *fileState) peek(n int) byte {
	if s.off+n < len(s.f.Data) {
		return s.f.Data[s.off+n]
	}
	return 0
}

// Lexer zerlegt eine Quelldatei samt {$I}-Includes in Tokens und wertet dabei
// die Direktiven aus.
type Lexer struct {
	loader    *source.Loader
	files     []*fileState // Include-Stapel, oben die aktuelle Datei
	defines   source.Defines
	cond      source.Conditionals
	switches  map[byte]bool
	forced    map[byte]string // Schalter aus der Kommandozeile: Name der Option (Etappe 41)
	frozen    string          // Schalter, die feststehen: O, D, R ab dem Programmkopf, T ab dem Deklarationsteil
	stackSize int
	heapMin   uint64     // heapmin aus {$M}, sonst 0
	heapMax   uint64     // heapmax aus {$M}, gültig mit hasHeap
	hasHeap   bool       // die letzte {$M}-Direktive nennt heapmax
	heapPos   source.Pos // Stelle der letzten {$M}-Direktive mit heapmax
	appType   string     // CONSOLE oder GUI aus {$APPTYPE}, sonst ""
	resources []Resource
	typeMode  bool
	prev      Kind
	align     uint8 // größte Ausrichtung von Feldern aus {$A n}/{$ALIGN n} (Etappe 60)
}

// defaultSwitches sind die Voreinstellungen der Schalter von TP 7.0 (an
// TPC gemessen); abweichend ist P (offene Parameter, dort aus) an, weil sie
// immer gelten (Etappe 47), wie die Vorgabe in Delphi; O ist wie in Delphi die Optimierung
// (Vorgabe an, Etappe 41). Wirkung haben I und V (Etappe 22a) sowie O, D
// und R (Etappe 41, für das ganze Programm) und T (Etappe 48, je Datei); die
// übrigen werden nur für {$IFOPT} mitgeführt. A (Etappe 60) ist die Ausrichtung
// von Records: A+ heißt {$A8}, A- {$A1} (Lexer.align).
var defaultSwitches = map[byte]bool{
	'A': true, 'B': false, 'D': true, 'E': true, 'F': false, 'G': false, 'I': true, 'L': true,
	'N': false, 'O': true, 'P': true, 'Q': false, 'R': false, 'S': true, 'T': false, 'V': true,
	'X': true, 'Y': true,
}

// programSwitches gelten für das ganze Programm (Etappe 41): Maßgeblich ist
// der Stand in der Hauptdatei nach dem Programmkopf.
const programSwitches = "ODR"

// fileSwitches gelten für das Programm bzw. die Unit, in der sie stehen
// (Etappe 48, globale Direktive in TP 7): Maßgeblich ist der Stand vor dem
// Deklarationsteil.
const fileSwitches = "T"

// New öffnet die Datei name aus dem Loader. defines sind die bedingten Symbole
// zu Beginn (siehe source.NewDefines); der Lexer arbeitet auf einer Kopie.
func New(loader *source.Loader, name string, defines source.Defines) (*Lexer, error) {
	f, err := loader.Load(name)
	if err != nil {
		var se *source.Error
		if errors.As(err, &se) {
			return nil, se
		}
		return nil, source.Errorf(source.Pos{File: name}, source.ErrFileNotFound, "")
	}
	if reason := loader.Use(f, false); reason != "" {
		return nil, source.Errorf(source.Pos{File: name}, source.ErrSourceTooLarge, "%s", reason)
	}
	l := &Lexer{
		loader:   loader,
		files:    []*fileState{{f: f, line: 1}},
		defines:  defines.Clone(),
		switches: map[byte]bool{},
		prev:     -1,
		align:    8,
	}
	for k, v := range defaultSwitches {
		l.switches[k] = v
	}
	return l, nil
}

// Force setzt Schalter c ('O', 'D' oder 'R') wie die Option opt der
// Kommandozeile (etwa "-noopt" für O-) und vor dem ersten Token. Eine
// Direktive, die ihn auf den anderen Wert setzt, ist dann Error 917
// (Etappe 41).
func (l *Lexer) Force(c byte, on bool, opt string) {
	if l.forced == nil {
		l.forced = map[byte]string{}
	}
	l.switches[c], l.forced[c] = on, opt
}

// FreezeSwitches meldet, dass der Programmkopf gelesen ist (der Parser ruft
// es vor uses): Danach ist eine Direktive, die O, D oder R ändert, Error 917.
func (l *Lexer) FreezeSwitches() { l.frozen += programSwitches }

// FreezeFileSwitches meldet, dass der Deklarationsteil beginnt (der Parser
// ruft es nach uses in Programm und Interface): Danach ist eine Direktive, die
// T ändert, Error 17 wie in TP 7.0 (Etappe 48).
func (l *Lexer) FreezeFileSwitches() { l.frozen += fileSwitches }

// Switch liefert den Stand von Schalter c (Großbuchstabe).
func (l *Lexer) Switch(c byte) bool { return l.switches[c] }

// setSwitch setzt Schalter c aus einer Direktive an pos.
func (l *Lexer) setSwitch(c byte, on bool, pos source.Pos) error {
	if opt, ok := l.forced[c]; ok && l.switches[c] != on {
		return source.Errorf(pos, source.ErrSwitchConflict, "{$%c%s} contradicts %s", c, plusMinus(on), opt)
	}
	if strings.IndexByte(l.frozen, c) >= 0 && l.switches[c] != on {
		if strings.IndexByte(fileSwitches, c) >= 0 { // wie TP 7.0
			return source.Errorf(pos, source.ErrInvalidDirective, "{$%c%s} in or after the declaration part", c, plusMinus(on))
		}
		return source.Errorf(pos, source.ErrSwitchConflict, "{$%c%s} after the program heading", c, plusMinus(on))
	}
	l.switches[c] = on
	if c == 'A' {
		l.align = 1
		if on {
			l.align = 8
		}
	}
	return nil
}

func plusMinus(on bool) string {
	if on {
		return "+"
	}
	return "-"
}

// SetTypeMode legt fest, ob ein folgendes ^ als Zeigertyp gelesen wird. Der
// Parser setzt den Modus, bevor er an einer Stelle weiterliest, an der ein Typ
// beginnt (nach "=" im type-Teil, nach ":" in Deklarationen, nach "of"), weil
// ^C dort ein Zeiger auf den Typ C und kein Steuerzeichen ist.
func (l *Lexer) SetTypeMode(on bool) { l.typeMode = on }

// StackSize liefert den ersten Wert der letzten {$M}-Direktive, sonst 0.
func (l *Lexer) StackSize() int { return l.stackSize }

// HeapMin liefert heapmin der letzten {$M}-Direktive (dritte Form
// {$M stack,heapmin,heapmax}), sonst 0.
func (l *Lexer) HeapMin() uint64 { return l.heapMin }

// HeapMax liefert heapmax der letzten {$M}-Direktive (zweiter Wert von
// {$M stack,heapmax} bzw. dritter von {$M stack,heapmin,heapmax}); ok ist
// false, wenn sie keinen nennt. Die Werte prüft der Lexer nur auf 64 Bit;
// gegen die Breite von Cardinal des Ziels prüft der Compiler (Etappe 32).
func (l *Lexer) HeapMax() (max uint64, ok bool) { return l.heapMax, l.hasHeap }

// HeapPos liefert die Stelle der letzten {$M}-Direktive mit heapmax (für
// Fehlermeldungen zu HeapMin und HeapMax).
func (l *Lexer) HeapPos() source.Pos { return l.heapPos }

// AppType liefert CONSOLE oder GUI aus der letzten {$APPTYPE}-Direktive
// (wie Delphi, Etappe 23), sonst "".
func (l *Lexer) AppType() string { return l.appType }

// ResourceKind unterscheidet die Direktiven, die Ressourcen einbinden
// (Etappe 30).
type ResourceKind int

const (
	// ResFile ist eine .res-Datei aus {$R datei} oder {$RESOURCE datei}.
	ResFile ResourceKind = iota
	// ResIcon ist eine .ico-Datei aus {$ICON datei}.
	ResIcon
	// ResManifest ist ein Anwendungsmanifest aus {$MANIFEST datei}.
	ResManifest
)

// Resource ist eine Direktive, die eine Ressourcendatei einbindet. Der Lexer
// liest die Datei nicht; das tut der Compiler nur für das Ziel win32.
type Resource struct {
	Kind ResourceKind
	// Name ist der Dateiname wie im Quelltext, mit Standardendung und
	// aufgelöstem "*".
	Name string
	// Dir ist das Verzeichnis für source.Loader.Resolve (bei "*" das der Unit
	// bzw. des Programms, sonst das der Datei mit der Direktive).
	Dir string
	// Pos ist die Stelle der Direktive.
	Pos source.Pos
}

// Resources liefert die Ressourcen-Direktiven in Quelltextreihenfolge.
func (l *Lexer) Resources() []Resource { return l.resources }

func (l *Lexer) cur() *fileState { return l.files[len(l.files)-1] }

func (l *Lexer) posAt(s *fileState, off int) source.Pos {
	if s.colLine != s.lineStart || off < s.colOff || s.colOff < s.lineStart {
		s.colLine, s.colOff, s.col = s.lineStart, s.lineStart, 0
	}
	s.col += utf8.RuneCount(s.f.Data[s.colOff:off])
	s.colOff = off
	return source.Pos{File: s.f.Name, Line: s.line, Col: s.col + 1}
}

func (l *Lexer) pos() source.Pos { s := l.cur(); return l.posAt(s, s.off) }

func (l *Lexer) errorf(code int, detail string, args ...any) error {
	return source.Errorf(l.pos(), code, detail, args...)
}

// Next liefert das nächste Token. Nach dem Ende kommt immer wieder EOF.
func (l *Lexer) Next() (Token, error) {
	tok, err := l.next()
	if err != nil {
		return Token{}, err
	}
	if tok.Kind != EOF && l.loader.Token() {
		return Token{}, source.Errorf(tok.Pos, source.ErrProgramTooLarge, "more than %d tokens", l.loader.TokenLimit())
	}
	if err := l.loader.Canceled(); err != nil {
		return Token{}, err
	}
	tok.IOChecks = l.switches['I']
	tok.StrictVarStrings = l.switches['V']
	tok.Align = l.align
	l.prev = tok.Kind
	return tok, nil
}

func (l *Lexer) next() (Token, error) {
	if err := l.skipTrivia(); err != nil {
		return Token{}, err
	}
	s := l.cur()
	pos := l.pos()
	if s.eof() {
		return Token{Kind: EOF, Pos: pos}, nil
	}
	start := s.off
	c := s.f.Data[s.off]
	tok := Token{Pos: pos}
	switch {
	case isLetter(c) || c == '_':
		for s.off < len(s.f.Data) && isIdentChar(s.f.Data[s.off]) {
			s.off++
		}
		tok.Text = string(s.f.Data[start:s.off])
		tok.Name = strings.ToLower(tok.Text)
		if k, ok := keywords[tok.Name]; ok {
			tok.Kind = k
		} else {
			tok.Kind = Ident
			if len(tok.Name) > MaxIdentLen {
				tok.Name = tok.Name[:MaxIdentLen]
			}
		}
		return tok, nil
	case isDigit(c):
		return l.number(tok)
	case c == '$':
		s.off++
		if !isHexDigit(s.peek(0)) {
			return Token{}, source.Errorf(pos, source.ErrIntConst, "")
		}
		for isHexDigit(s.peek(0)) {
			s.off++
		}
		tok.Kind, tok.Text = Int, string(s.f.Data[start:s.off])
		return tok, nil
	case c == '\'' || c == '#' || (c == '^' && l.ctrlCharAhead(true)):
		return l.stringConst(tok)
	case c >= utf8.RuneSelf:
		r, _ := utf8.DecodeRune(s.f.Data[s.off:])
		return Token{}, source.Errorf(pos, source.ErrNonASCII, "%q", r)
	}

	next := s.peek(1)
	for _, p := range pairSymbols {
		if p.first == c && p.second == next {
			s.off += 2
			tok.Kind, tok.Text = p.kind, p.text
			return tok, nil
		}
	}
	k := singleSymbols[c]
	if k == EOF { // EOF (0) steht in der Tabelle für „kein Symbol“
		// TP-ANNAHME: Ein unzulässiges ASCII-Zeichen ergibt Error 5.
		return Token{}, source.Errorf(pos, source.ErrSyntax, "invalid character %q", rune(c))
	}
	s.off++
	tok.Kind, tok.Text = k, string(c)
	return tok, nil
}

// number liest eine Ganzzahl oder eine Real-Konstante.
func (l *Lexer) number(tok Token) (Token, error) {
	s := l.cur()
	start := s.off
	digits := func() int {
		n := 0
		for isDigit(s.peek(0)) {
			s.off++
			n++
		}
		return n
	}
	digits()
	tok.Kind = Int
	// "1..5" und "1.)" sind Ganzzahl plus Symbol; nur "1.5" ist eine Real-Zahl.
	if s.peek(0) == '.' && isDigit(s.peek(1)) {
		s.off++
		digits()
		tok.Kind = Real
	}
	if c := s.peek(0); c == 'e' || c == 'E' {
		s.off++
		if c := s.peek(0); c == '+' || c == '-' {
			s.off++
		}
		if digits() == 0 {
			return Token{}, source.Errorf(tok.Pos, source.ErrRealConst, "")
		}
		tok.Kind = Real
	}
	tok.Text = string(s.f.Data[start:s.off])
	return tok, nil
}

// ctrlCharAhead meldet, ob an der aktuellen Stelle (auf "^") ein Steuerzeichen
// wie ^M steht. atTokenStart gilt für den Beginn eines Tokens: Dann darf das ^ weder
// im Typmodus noch nach einem Operanden stehen (dort ist es ein Zeiger-Symbol).
func (l *Lexer) ctrlCharAhead(atTokenStart bool) bool {
	s := l.cur()
	c := s.peek(1)
	if !(c >= '@' && c <= '_' || c >= 'a' && c <= 'z') {
		return false
	}
	// ^Integer ist nie ein Steuerzeichen mit folgendem Bezeichner.
	if isIdentChar(s.peek(2)) {
		return false
	}
	if atTokenStart {
		if l.typeMode {
			return false
		}
		switch l.prev {
		case Ident, RParen, RBrack, Caret:
			return false
		}
	}
	return true
}

// stringConst liest eine Zeichenkettenkonstante: eine lückenlose Folge aus
// 'Text' (mit ” für ein Hochkomma), #nnn, #$hh und ^X.
//
// Im Literal sind Steuerzeichen außer Tabulator und Noncharacters verboten
// (Error 907; über #n bleiben Steuerzeichen erreichbar). #n bis 255 ist ein
// Byte, darüber (bis 65535, ohne Surrogate und Noncharacters) ein Zeichen,
// das als UTF-8 eingesetzt wird; besteht das Token aus genau einem solchen
// #n, steht der Codepoint in tok.CodePoint (WideChar-Konstante).
func (l *Lexer) stringConst(tok Token) (Token, error) {
	s := l.cur()
	start := s.off
	var val []byte
	pieces := 0
	var wide rune
loop:
	for !s.eof() {
		switch c := s.f.Data[s.off]; {
		case c == '\'':
			pieces++
			s.off++
			for {
				if s.eof() || s.f.Data[s.off] == '\n' || s.f.Data[s.off] == '\r' {
					return Token{}, source.Errorf(tok.Pos, source.ErrStringExceedsLine, "")
				}
				b := s.f.Data[s.off]
				if b < 0x20 && b != '\t' {
					return Token{}, source.Errorf(l.posAt(s, s.off), source.ErrInvalidStringChar,
						"control character U+%04X; use #%d", b, b)
				}
				if b >= 0xEF { // Noncharacters beginnen mit EF B7, EF BF oder F0..F4
					if r, _ := utf8.DecodeRune(s.f.Data[s.off:]); source.IsNoncharacter(r) {
						return Token{}, source.Errorf(l.posAt(s, s.off), source.ErrInvalidStringChar,
							"noncharacter U+%04X", r)
					}
				}
				s.off++
				if b == '\'' {
					if s.peek(0) != '\'' {
						break
					}
					s.off++
				}
				val = append(val, b)
			}
		case c == '#':
			pieces++
			numPos := l.pos()
			s.off++
			base, ok := 10, isDigit
			if s.peek(0) == '$' {
				s.off++
				base, ok = 16, isHexDigit
			}
			ds := s.off
			for ok(s.peek(0)) {
				s.off++
			}
			if ds == s.off {
				return Token{}, source.Errorf(numPos, source.ErrIntConst, "")
			}
			n, err := strconv.ParseUint(string(s.f.Data[ds:s.off]), base, 32)
			switch r := rune(n); {
			case err != nil || n > 0xFFFF:
				return Token{}, source.Errorf(numPos, source.ErrConstOutOfRange, "")
			case r >= 0xD800 && r <= 0xDFFF:
				return Token{}, source.Errorf(numPos, source.ErrConstOutOfRange, "surrogate")
			case source.IsNoncharacter(r):
				return Token{}, source.Errorf(numPos, source.ErrConstOutOfRange, "noncharacter")
			case n <= 255:
				val = append(val, byte(n))
			default:
				val = utf8.AppendRune(val, r)
				wide = r
			}
		case c == '^' && l.ctrlCharAhead(s.off == start):
			pieces++
			// ^a ist gleichbedeutend mit ^A (an TP 7.0 gemessen)
			ch := s.peek(1)
			if ch >= 'a' && ch <= 'z' {
				ch -= 'a' - 'A'
			}
			val = append(val, ch^0x40)
			s.off += 2
		default:
			break loop
		}
	}
	tok.Kind = String
	tok.Text = string(s.f.Data[start:s.off])
	tok.Value = string(val)
	if pieces == 1 && wide != 0 {
		tok.CodePoint = wide
	}
	return tok, nil
}

// skipTrivia überspringt Leerraum, Kommentare und inaktive Bereiche, wertet
// Direktiven aus und kehrt am Ende einer Include-Datei in die einbindende zurück.
func (l *Lexer) skipTrivia() error {
	for {
		s := l.cur()
		if s.eof() {
			if len(l.files) > 1 {
				l.files = l.files[:len(l.files)-1]
				continue
			}
			if pos, open := l.cond.Open(); open {
				return source.Errorf(l.pos(), source.ErrEndifMissing, "directive at %d,%d", pos.Line, pos.Col)
			}
			return nil
		}
		c := s.f.Data[s.off]
		switch {
		case c == '\n':
			s.off++
			s.line, s.lineStart = s.line+1, s.off
			continue
		case c <= ' ':
			s.off++
			continue
		case c == '{':
			if err := l.comment(1, "}"); err != nil {
				return err
			}
			continue
		case c == '(' && s.peek(1) == '*':
			if err := l.comment(2, "*)"); err != nil {
				return err
			}
			continue
		}
		if l.cond.Active() {
			return nil
		}
		// Inaktiver Bereich: Strings überspringen, damit darin keine
		// Kommentarzeichen gesehen werden; sonst Byte für Byte weiter.
		s.off++
		if c == '\'' {
			for !s.eof() && s.f.Data[s.off] != '\'' && s.f.Data[s.off] != '\n' {
				s.off++
			}
			if !s.eof() && s.f.Data[s.off] == '\'' {
				s.off++
			}
		}
	}
}

// comment überspringt einen Kommentar, der mit open Bytes beginnt und mit
// closer endet, und wertet ihn als Direktive aus, wenn er mit $ beginnt.
func (l *Lexer) comment(open int, closer string) error {
	s := l.cur()
	pos := l.pos()
	s.off += open
	bodyStart := s.off
	for {
		if s.eof() {
			return source.Errorf(pos, source.ErrUnexpectedEOF, "unterminated comment")
		}
		if strings.HasPrefix(string(s.f.Data[s.off:min(s.off+len(closer), len(s.f.Data))]), closer) {
			break
		}
		if s.f.Data[s.off] == '\n' {
			s.line, s.lineStart = s.line+1, s.off+1
		}
		s.off++
	}
	body := string(s.f.Data[bodyStart:s.off])
	s.off += len(closer)
	if strings.HasPrefix(body, "$") {
		return l.directive(body[1:], pos)
	}
	return nil
}

// directive wertet eine Compilerdirektive aus (Text nach dem $).
func (l *Lexer) directive(text string, pos source.Pos) error {
	n := 0
	for n < len(text) && isIdentChar(text[n]) {
		n++
	}
	name := strings.ToUpper(text[:n])
	rest := text[n:]
	arg := strings.TrimSpace(rest)
	bad := func(detail string) error {
		return source.Errorf(pos, source.ErrInvalidDirective, "%s", detail)
	}

	// Bedingte Übersetzung wird auch in inaktiven Bereichen verfolgt.
	switch name {
	case "IFDEF", "IFNDEF", "IFOPT":
		if !l.cond.Active() {
			l.cond.If(pos, false)
			return nil
		}
		var cond bool
		if name == "IFOPT" {
			if len(arg) < 2 || (arg[1] != '+' && arg[1] != '-') {
				return bad("{$IFOPT} expects a switch like I+")
			}
			val, ok := l.switches[upper(arg[0])]
			if !ok {
				return bad("unknown switch " + arg[:1])
			}
			cond = val == (arg[1] == '+')
		} else {
			sym := identPrefix(arg)
			if sym == "" {
				return source.Errorf(pos, source.ErrIdentExpected, "conditional symbol")
			}
			cond = l.defines.Defined(sym) == (name == "IFDEF")
		}
		l.cond.If(pos, cond)
		return nil
	case "ELSE":
		return l.cond.Else(pos)
	case "ENDIF":
		return l.cond.EndIf(pos)
	}
	if !l.cond.Active() {
		return nil
	}

	switch {
	case name == "DEFINE" || name == "UNDEF":
		sym := identPrefix(arg)
		if sym == "" {
			return source.Errorf(pos, source.ErrIdentExpected, "conditional symbol")
		}
		if name == "DEFINE" {
			l.defines.Define(sym)
		} else {
			l.defines.Undef(sym)
		}
	case len(name) == 1 && (strings.HasPrefix(rest, "+") || strings.HasPrefix(rest, "-")):
		// Schalterliste wie {$I-,R+}
		for t := text; ; {
			if len(t) < 2 || !isLetter(t[0]) || (t[1] != '+' && t[1] != '-') {
				return bad("switch expected")
			}
			if err := l.setSwitch(upper(t[0]), t[1] == '+', pos); err != nil {
				return err
			}
			t = t[2:]
			if !strings.HasPrefix(t, ",") {
				break
			}
			t = t[1:]
		}
	case name == "I" || name == "INCLUDE":
		if name == "INCLUDE" && isSwitchArg(arg) {
			return bad("file name expected")
		}
		file, err := fileArg(arg, pos)
		if err != nil {
			return err
		}
		return l.include(file, pos)
	case name == "R" && isSwitchArg(arg):
		// {$R +} mit Leerzeichen: der Schalter der Bereichsprüfung
		return l.setSwitch('R', arg == "+", pos)
	case name == "R" || name == "RESOURCE" || name == "ICON" || name == "MANIFEST":
		if isSwitchArg(arg) {
			return bad("file name expected")
		}
		return l.resource(name, arg, pos)
	case name == "M":
		// {$M stack}, {$M stack,heapmax} (wie Free Pascal) oder
		// {$M stack,heapmin,heapmax} (Etappe 32)
		parts := strings.Split(arg, ",")
		if len(parts) > 3 {
			return bad("{$M stack,heapmin,heapmax} expected")
		}
		v, ok := parseNumber(strings.TrimSpace(parts[0]))
		if !ok || v <= 0 {
			return bad("stack size expected")
		}
		// TP-ANNAHME: Ein zu großer Wert ist wie ein fehlender ein Fehler in
		// der Direktive (Error 17).
		if max := l.loader.StackLimit(); max >= 0 && v > max {
			return bad("stack size above " + strconv.Itoa(max))
		}
		var heap [2]uint64
		for i, p := range parts[1:] {
			h, err := parseUint(strings.TrimSpace(p))
			if errors.Is(err, strconv.ErrRange) {
				return bad("heap size above " + strconv.FormatUint(math.MaxUint64, 10))
			}
			if err != nil {
				return bad("heap size expected")
			}
			heap[i] = h
		}
		l.stackSize, l.heapMin, l.heapMax, l.hasHeap = v, 0, 0, len(parts) > 1
		switch len(parts) {
		case 2:
			l.heapMax = heap[0]
		case 3:
			if heap[0] > heap[1] {
				return bad("heapmin above heapmax")
			}
			l.heapMin, l.heapMax = heap[0], heap[1]
		}
		if l.hasHeap {
			l.heapPos = pos
		}
	case name == "ALIGN" || len(name) > 1 && name[0] == 'A' && isDigit(name[1]) && arg == "":
		// {$A1}, {$A2}, {$A4}, {$A8} und {$ALIGN n} wie Delphi (Etappe 60)
		v := arg
		if name != "ALIGN" {
			v = name[1:]
		}
		switch v {
		case "1", "2", "4", "8":
			l.align = v[0] - '0'
			l.switches['A'] = l.align > 1
		default:
			return bad("{$A} expects 1, 2, 4 or 8")
		}
	case name == "APPTYPE":
		t := strings.ToUpper(arg)
		if t != "CONSOLE" && t != "GUI" {
			return bad("CONSOLE or GUI expected")
		}
		l.appType = t
	}
	// Alle übrigen Direktiven werden ignoriert.
	return nil
}

// isSwitchArg meldet, ob das Argument einer Direktive nur "+" oder "-" ist.
func isSwitchArg(arg string) bool { return arg == "+" || arg == "-" }

// fileArg liefert den Dateinamen im Argument einer Direktive: in Hochkommas
// (für Namen mit Leerzeichen, ” steht für ein Hochkomma) oder unverändert.
func fileArg(arg string, pos source.Pos) (string, error) {
	if !strings.HasPrefix(arg, "'") {
		return arg, nil
	}
	if len(arg) < 2 || !strings.HasSuffix(arg, "'") {
		return "", source.Errorf(pos, source.ErrInvalidFileName, "%s", arg)
	}
	return strings.ReplaceAll(arg[1:len(arg)-1], "''", "'"), nil
}

// resourceExt ist die Standardendung je Ressourcen-Direktive.
var resourceExt = map[string]string{"R": ".res", "RESOURCE": ".res", "ICON": ".ico", "MANIFEST": ".manifest"}

// resource merkt sich eine Ressourcen-Direktive (Etappe 30). Ohne Endung
// gilt die Standardendung; ein "*" am Anfang steht wie in Delphi für den
// Namen der Unit bzw. des Programms ohne Endung ({$R *.res}), auch wenn die
// Direktive in einer Include-Datei steht.
func (l *Lexer) resource(directive, arg string, pos source.Pos) error {
	name, err := fileArg(arg, pos)
	if err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return source.Errorf(pos, source.ErrInvalidFileName, "")
	}
	dir := path.Dir(l.cur().f.Name)
	if strings.HasPrefix(name, "*") {
		root := l.files[0].f.Name
		base := path.Base(root)
		name = strings.TrimSuffix(base, path.Ext(base)) + name[1:]
		dir = path.Dir(root)
	}
	if path.Ext(strings.ReplaceAll(name, `\`, "/")) == "" {
		name += resourceExt[directive]
	}
	kind := ResFile
	switch directive {
	case "ICON":
		kind = ResIcon
	case "MANIFEST":
		kind = ResManifest
	}
	l.resources = append(l.resources, Resource{Kind: kind, Name: name, Dir: dir, Pos: pos})
	return nil
}

// include öffnet eine {$I datei}-Datei. Ohne Endung wird .pas angenommen.
// Eine Datei, die schon auf dem Include-Stapel liegt, ergibt sofort Error 9.
// TP-ANNAHME: Die Nummer ist die für zu tiefe Schachtelung; wir erkennen den
// Zyklus schon bei der ersten Wiederholung statt erst an der Tiefengrenze.
// Jede Einbindung zählt für die Grenzen der Quelltextmenge (source.Loader.Use).
func (l *Lexer) include(name string, pos source.Pos) error {
	if name == "" {
		return source.Errorf(pos, source.ErrInvalidFileName, "")
	}
	if path.Ext(strings.ReplaceAll(name, `\`, "/")) == "" {
		name += ".pas"
	}
	if len(l.files) >= maxIncludeDepth {
		return source.Errorf(pos, source.ErrTooManyNestedFiles, "")
	}
	found, err := l.loader.Resolve(name, path.Dir(l.cur().f.Name))
	if err != nil {
		if source.IsInvalidName(err) {
			return source.Errorf(pos, source.ErrInvalidFileName, "%s", name)
		}
		return source.Errorf(pos, source.ErrFileNotFound, "%s", name)
	}
	f, err := l.loader.Load(found)
	if err != nil {
		var se *source.Error
		if errors.As(err, &se) {
			return se
		}
		if errors.Is(err, fs.ErrNotExist) {
			return source.Errorf(pos, source.ErrFileNotFound, "%s", name)
		}
		return source.Errorf(pos, source.ErrFileNotFound, "%s: %v", name, err)
	}
	for _, open := range l.files {
		if open.f == f {
			return source.Errorf(pos, source.ErrTooManyNestedFiles, "circular include of %s", f.Name)
		}
	}
	if reason := l.loader.Use(f, true); reason != "" {
		return source.Errorf(pos, source.ErrSourceTooLarge, "%s", reason)
	}
	l.files = append(l.files, &fileState{f: f, line: 1})
	return nil
}

func parseNumber(s string) (int, bool) {
	base := 10
	if strings.HasPrefix(s, "$") {
		s, base = s[1:], 16
	}
	v, err := strconv.ParseInt(s, base, 32)
	return int(v), err == nil
}

// parseUint liest eine Zahl ohne Vorzeichen, dezimal oder hexadezimal ($),
// bis 64 Bit.
func parseUint(s string) (uint64, error) {
	base := 10
	if strings.HasPrefix(s, "$") {
		s, base = s[1:], 16
	}
	v, err := strconv.ParseUint(s, base, 64)
	if err != nil && errors.Is(err, strconv.ErrRange) {
		return 0, strconv.ErrRange
	}
	return v, err
}

func identPrefix(s string) string {
	n := 0
	for n < len(s) && isIdentChar(s[n]) {
		n++
	}
	if n == 0 || isDigit(s[0]) {
		return ""
	}
	return s[:n]
}

func upper(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - ('a' - 'A')
	}
	return c
}

func isLetter(c byte) bool    { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isDigit(c byte) bool     { return c >= '0' && c <= '9' }
func isIdentChar(c byte) bool { return isLetter(c) || isDigit(c) || c == '_' }
func isHexDigit(c byte) bool  { return isDigit(c) || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' }
