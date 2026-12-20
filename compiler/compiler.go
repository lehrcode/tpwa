// Package compiler übersetzt Turbo-Pascal-7.0-Quelltext in ein
// WebAssembly-Modul (Ziel wasip1), ein Windows-Programm (Ziele win32 und
// win64) oder ein Linux-Programm (Ziele linux64 und linux32).
//
// Das Paket nutzt nur die Go-Standardbibliothek und baut auch mit GOOS=js und
// GOOS=wasip1. Quelltexte werden ausschließlich über Options.FS gelesen, damit
// sie etwa in einem Server aus dem Speicher kommen können.
//
// Die System-Unit (rtl/system.pas, eingebettet über das Paket rtl) wird
// implizit mitgeprüft und mitübersetzt. Nicht unterstützte Sprachmittel
// melden Error 902 (docs/abweichungen.md).
//
// # Einbetten in Server
//
// Compile und Check dürfen Quelltexte aus fremder Hand übersetzen. Garantiert
// ist:
//
//   - Das Ergebnis ist immer ein Modul, ein *Diagnostic (Fehler im
//     Quelltext), ctx.Err() (Abbruch) oder ein Fehler mit ErrInternal (Fehler
//     im Compiler, abgefangene Panic). Was Go nicht abfangen kann –
//     Überlauf des Go-Stacks und Speichermangel –, verhindern die Grenzen
//     unten; geprüft mit Extremfällen und Fuzzing (FuzzCompile).
//   - Arbeit und Speicher sind über Options.Limits begrenzt: Quelltextmenge
//     (auch über {$I} vervielfacht), Tokens, Schachtelungstiefe, statische
//     Daten, Stackgröße. Die Voreinstellungen gelten auch, wenn Limits
//     nicht gesetzt ist; jede Grenze lässt sich ändern oder abschalten.
//   - ctx wird zwischen den Phasen, im Lexer alle 4096 Tokens und in der
//     Typprüfung je Routine geprüft.
//   - Der Compiler startet keine Goroutinen, hat keinen globalen
//     veränderlichen Zustand und liest nur über Options.FS.
//
// Nicht garantiert ist eine harte Obergrenze für den Speicher des ganzen
// Prozesses: Die Grenzen halten den Verbrauch einer Übersetzung klein (die
// Tests verlangen unter 64 MB für die bekannten Extremfälle), aber viele
// gleichzeitige Übersetzungen addieren sich. Wer fremde Eingaben in einem
// gemeinsam genutzten Server übersetzt, sollte dafür zusätzlich einen
// eigenen Prozess mit Speichergrenze verwenden.
package compiler

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path"

	"github.com/lehrcode/tpwa/compiler/internal/amd64"
	"github.com/lehrcode/tpwa/compiler/internal/analysis"
	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/check"
	"github.com/lehrcode/tpwa/compiler/internal/codegen"
	"github.com/lehrcode/tpwa/compiler/internal/elf"
	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/compiler/internal/lexer"
	"github.com/lehrcode/tpwa/compiler/internal/parser"
	"github.com/lehrcode/tpwa/compiler/internal/pe"
	"github.com/lehrcode/tpwa/compiler/internal/source"
	"github.com/lehrcode/tpwa/compiler/internal/types"
	"github.com/lehrcode/tpwa/compiler/internal/x86"
	"github.com/lehrcode/tpwa/rtl"
)

// Target wählt die Ziel-ABI des erzeugten Moduls.
type Target int

const (
	// TargetWASIP1 erzeugt ein Modul für WASI Preview 1 (wazero, wasmtime, Node).
	TargetWASIP1 Target = iota

	// Deprecated: TargetWASI ist der alte Name von TargetWASIP1.
	TargetWASI = TargetWASIP1

	// TargetWin32 erzeugt ein Windows-Programm (PE32-.exe für x86, ab
	// Windows 2000, SSE2).
	TargetWin32 Target = 1

	// TargetWin64 erzeugt ein 64-Bit-Windows-Programm (PE32+-.exe für AMD64,
	// ab Windows 7).
	TargetWin64 Target = 2

	// TargetLinux64 erzeugt ein statisches 64-Bit-Programm für GNU/Linux
	// (ELF für x86-64, ohne libc, nur Systemaufrufe; Etappe 55).
	TargetLinux64 Target = 3

	// TargetLinux32 erzeugt ein statisches 32-Bit-Programm für GNU/Linux
	// (ELF für i386, SSE2, nur Systemaufrufe; Etappe 57). Auf 64-Bit-Linux
	// läuft es über die IA32-Emulation des Kernels.
	TargetLinux32 Target = 4
)

// Options steuert die Übersetzung.
type Options struct {
	// Target ist die Ziel-ABI.
	Target Target
	// FS liefert die Quelltexte; im Browser z. B. ein fstest.MapFS.
	// Alle Pfade sind fs.FS-Pfade (Schrägstriche, relativ zur Wurzel von FS).
	FS fs.FS
	// IncludePaths sind zusätzliche Suchpfade für Units und {$I}.
	IncludePaths []string
	// Defines sind Symbole, die wie {$DEFINE} vorab gesetzt werden.
	Defines []string
	// StackSize ist die Größe des Schatten-Stacks in Byte; 0 bedeutet {$M} oder 1 MB.
	StackSize int
	// NoLines lässt Zeilentabelle und Name Section weg.
	NoLines bool
	// NoOptimize schaltet die Optimierungen ab (Etappe 33), etwa zur
	// Fehlersuche im Compiler: kein Vereinfachen des Kontrollflusses, eine
	// Quelltextstelle an jeder Anweisung und nach jedem Aufruf, unter win32
	// keine kurzen Sprünge und keine besondere Befehlsauswahl.
	NoOptimize bool
	// RangeChecks schaltet die Bereichsprüfung ein wie {$R+} (Etappe 41):
	// Array- und String-Indizes, Zuweisungen an Teilbereiche, Aufzählungen
	// und kleinere Ganzzahltypen; ein Verstoß ist Runtime error 201.
	//
	// {$O-}, {$D-} und {$R+} in der Hauptdatei wirken wie NoOptimize,
	// NoLines und RangeChecks für das ganze Programm; eine Direktive, die
	// einer gesetzten Option widerspricht ({$O+} mit NoOptimize, {$D+} mit
	// NoLines, {$R-} mit RangeChecks), ist Error 917.
	RangeChecks bool
	// Limits begrenzt Arbeit und Speicher der Übersetzung, etwa für
	// Quelltexte aus fremder Hand; der Nullwert sind sichere Voreinstellungen.
	Limits Limits

	// forceFrame legt alle Variablen in den Frame (nur für Tests im Paket).
	forceFrame bool
	// inspect bekommt die IR nach der Codegenerierung, mit der Ablage der
	// Variablen (nur für Tests im Paket).
	inspect func(*ir.Module)
}

// Limits begrenzt, wie viel Arbeit und Speicher eine Übersetzung kostet. In
// jedem Feld bedeutet 0 die Voreinstellung und eine negative Zahl, dass die
// Grenze abgeschaltet ist. Die Voreinstellungen lassen auch große
// Lehrprogramme zu. Wird eine Grenze überschritten, liefert Compile ein
// *Diagnostic mit der angegebenen Nummer.
type Limits struct {
	// MaxDepth begrenzt die Schachtelung von Ausdrücken, Anweisungen, Typen,
	// typisierten Konstanten und Prozeduren (500; Error 904). Ketten wie
	// a+b+c zählen je Operator eine Ebene.
	MaxDepth int
	// MaxSourceBytes begrenzt den gelesenen Quelltext aller Dateien; jede
	// {$I}-Einbindung zählt erneut, die eingebettete Laufzeit nicht
	// (16 MB; Error 905).
	MaxSourceBytes int
	// MaxIncludes begrenzt die Anzahl der {$I}-Einbindungen (1000; Error 905).
	MaxIncludes int
	// MaxTokens begrenzt die Tokens aller Dateien und damit die Größe des
	// Syntaxbaums (2 000 000; Error 906).
	MaxTokens int
	// MaxStaticData begrenzt die Summe aller globalen Variablen und
	// typisierten Konstanten in Byte (256 MB; Error 49).
	MaxStaticData int64
	// MaxStackSize begrenzt die Größe des Schatten-Stacks aus {$M}
	// (Error 17) bzw. Options.StackSize (Fehler ohne Diagnostic) (256 MB).
	MaxStackSize int
	// MaxResourceBytes begrenzt die Summe der Dateien aus {$R}, {$ICON}
	// und {$MANIFEST} (nur Ziel win32; 16 MB; Error 905).
	MaxResourceBytes int
}

// Result ist das Ergebnis einer erfolgreichen Übersetzung.
type Result struct {
	// Wasm ist das binäre WebAssembly-Modul (Ziel wasip1).
	Wasm []byte
	// Exe ist das native Programm: .exe unter win32 und win64, ELF unter
	// linux64 und linux32.
	Exe []byte
}

// Diagnostic ist der Fehlertyp für Compilerfehler; er lässt sich mit errors.As
// aus dem Fehler von Compile und Check herausholen.
type Diagnostic struct {
	// File ist der Pfad der Quelldatei, wie er in Options.FS heißt.
	File string
	// Line und Col sind 1-basiert; 0 bedeutet „unbekannt“.
	Line, Col int
	// Code ist die TP-Fehlernummer.
	Code int
	// Msg ist der Fehlertext.
	Msg string
}

// Error formatiert die Meldung wie Turbo Pascal: "datei.pas(zeile,spalte): Error NN: Text".
// Ohne Positionsangabe entfällt der Klammerteil.
func (d *Diagnostic) Error() string {
	switch {
	case d.Line > 0 && d.Col > 0:
		return fmt.Sprintf("%s(%d,%d): Error %d: %s", d.File, d.Line, d.Col, d.Code, d.Msg)
	case d.Line > 0:
		return fmt.Sprintf("%s(%d): Error %d: %s", d.File, d.Line, d.Code, d.Msg)
	default:
		return fmt.Sprintf("%s: Error %d: %s", d.File, d.Code, d.Msg)
	}
}

// Compile übersetzt das Programm mainFile (ein Pfad in opts.FS) samt aller
// benutzten Units in ein WebAssembly-Modul.
//
// Compilerfehler werden als *Diagnostic geliefert. Ein Abbruch von ctx beendet
// die Übersetzung mit ctx.Err().
func Compile(ctx context.Context, mainFile string, opts Options) (*Result, error) {
	return compile(ctx, mainFile, opts, true)
}

// Check prüft das Programm mainFile wie Compile, erzeugt aber kein Modul.
func Check(ctx context.Context, mainFile string, opts Options) error {
	_, err := compile(ctx, mainFile, opts, false)
	return err
}

// ErrInternal kennzeichnet einen internen Fehler des Compilers (eine
// abgefangene Panic) im Unterschied zu Fehlern im Quelltext (*Diagnostic);
// errors.Is(err, ErrInternal) erkennt ihn. Ein Server sollte ihn protokollieren.
var ErrInternal = errors.New("compiler: interner Fehler")

func compile(ctx context.Context, mainFile string, opts Options, emit bool) (res *Result, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, fmt.Errorf("%w: %v", ErrInternal, r)
		}
	}()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if opts.FS == nil {
		return nil, errors.New("compiler: Options.FS ist nil")
	}
	if opts.Target < TargetWASIP1 || opts.Target > TargetLinux32 {
		return nil, fmt.Errorf("compiler: unbekanntes Ziel %d", opts.Target)
	}
	if opts.StackSize < 0 {
		return nil, fmt.Errorf("compiler: negative Stackgröße %d", opts.StackSize)
	}
	lim := opts.Limits
	if max := lim.MaxStackSize; max >= 0 {
		if max == 0 {
			max = source.DefaultMaxStackSize
		}
		if opts.StackSize > max {
			return nil, fmt.Errorf("compiler: Stackgröße %d über der Grenze %d", opts.StackSize, max)
		}
	}
	// Ziel- und Architektursymbole (targetDefines)
	opts.Defines = append(append([]string{}, opts.Defines...), targetDefines(opts.Target)...)
	loader := source.NewLoader(opts.FS, opts.IncludePaths)
	loader.MaxIncludes, loader.MaxSourceBytes = lim.MaxIncludes, lim.MaxSourceBytes
	loader.MaxTokens, loader.MaxStackSize = lim.MaxTokens, lim.MaxStackSize
	loader.Ctx = ctx
	lx, err := lexer.New(loader, mainFile, source.NewDefines(opts.Defines...))
	if err != nil {
		return nil, diagnostic(err)
	}
	forceSwitches(lx, opts)
	file, err := parser.ParseDepth(lx, lim.MaxDepth)
	if err != nil {
		return nil, diagnostic(err)
	}
	// {$O}, {$D} und {$R} der Hauptdatei gelten für das ganze Programm
	// (Etappe 41)
	opts.NoOptimize, opts.NoLines, opts.RangeChecks = !lx.Switch('O'), !lx.Switch('D'), lx.Switch('R')
	if err := checkHeapSize(lx, targetLayout(opts.Target)); err != nil {
		return nil, diagnostic(err)
	}
	system, err := parseSystem(opts.Defines)
	if err != nil {
		return nil, err
	}
	// Ressourcen in Übersetzungsreihenfolge: erst die Units, dann das Programm
	var resRefs []resourceRef
	units, embedded, err := loadUnits(ctx, file, loader, path.Dir(mainFile), opts, &resRefs)
	if err != nil {
		return nil, diagnostic(err)
	}
	resRefs = addResources(resRefs, lx, loader)
	conf := check.Config{System: system, Units: units, Embedded: embedded,
		MaxStaticData: lim.MaxStaticData, Layout: targetLayout(opts.Target), Ctx: ctx}
	if isLinux(opts.Target) {
		conf.NoExternal = targetName(opts.Target) // nur Systemaufrufe (Etappe 55)
	}
	info, err := check.Check(file, conf)
	if err != nil {
		return nil, diagnostic(err)
	}
	// Ressourcen nur unter Windows; unter wasip1 werden die Dateien nicht
	// gelesen (Etappe 30).
	var resources []pe.Resource
	if isWindows(opts.Target) {
		if resources, err = loadResources(resRefs, lim.MaxResourceBytes); err != nil {
			return nil, diagnostic(err)
		}
	}
	if !emit {
		return nil, nil
	}
	prog, ok := file.(*ast.Program)
	if !ok {
		return nil, &Diagnostic{File: mainFile, Code: source.ErrSyntax, Msg: "Syntax error (program expected, found a unit)"}
	}
	stack := int64(opts.StackSize)
	if stack == 0 {
		stack = int64(lx.StackSize())
	}
	if stack == 0 {
		stack = 1 << 20
	}
	irOpts := ir.Options{StackSize: stack, NoLines: opts.NoLines, NoOptimize: opts.NoOptimize,
		RangeChecks: opts.RangeChecks, Layout: targetLayout(opts.Target)}
	if h, ok := lx.HeapMax(); ok {
		irOpts.HeapMin, irOpts.HeapMax, irOpts.HasHeapMax = lx.HeapMin(), h, true
	}
	switch opts.Target {
	case TargetWin32:
		irOpts.DataBase = pe.FirstSectionVA // .data ist der erste Abschnitt der .exe
		irOpts.Windows = true
	case TargetWin64:
		irOpts.DataBase = pe.FirstSectionVA64 // .data ist der erste Abschnitt der .exe
		irOpts.Windows = true
	case TargetLinux64, TargetLinux32:
		irOpts.DataBase = elf.FirstSectionVA // .data ist der erste Abschnitt des Programms
		irOpts.Linux = true
	}
	m, err := ir.Lower(prog, system, info, irOpts)
	if err != nil {
		return nil, diagnostic(err)
	}
	// Nur erreichbare Routinen ins Modul (docs/etappen.md, Etappe 18)
	analysis.Prune(m)
	// Quelltextstellen für Laufzeitfehler (Etappe 33)
	if !opts.NoLines {
		ir.PlacePos(m, analysis.KeepsPos(m), ir.PosOptions{Optimize: !opts.NoOptimize, HardwarePC: isNative(opts.Target),
			InlineDiv64: opts.Target == TargetWin64 || opts.Target == TargetLinux64})
	}
	// Kontrollfluss aufräumen (Etappe 33), nach PlacePos: Line ist dann nur
	// noch eine Markierung
	if !opts.NoOptimize {
		for _, f := range m.Funcs {
			ir.Simplify(f)
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if opts.inspect != nil {
		defer opts.inspect(m)
	}
	if opts.Target == TargetWin32 {
		return compileWin32(m, lx.AppType(), opts, resources)
	}
	if opts.Target == TargetWin64 {
		return compileWin64(m, lx.AppType(), opts, resources)
	}
	if opts.Target == TargetLinux64 {
		return compileLinux64(m, opts)
	}
	if opts.Target == TargetLinux32 {
		return compileLinux32(m, opts)
	}
	wasm := codegen.Generate(m, codegen.Options{ForceFrame: opts.forceFrame, NoLines: opts.NoLines})
	return &Result{Wasm: wasm}, nil
}

// loadUnits sucht und parst alle Units, die von file aus per uses erreichbar
// sind: zuerst im Verzeichnis des Programms, dann in den IncludePaths, zuletzt
// unter den eingebetteten Laufzeit-Units (Crt, Dos …; bei den Windows-Zielen
// auch rtl/windows/ mit den Units Windows und CommDlg). Dateinamen sind der
// Unit-Name mit .pas; Groß-/Kleinschreibung ist egal.
func loadUnits(ctx context.Context, file ast.File, loader *source.Loader, dir string, opts Options, res *[]resourceRef) (map[string]*ast.Unit, map[*ast.Unit]bool, error) {
	units := map[string]*ast.Unit{}
	embedded := map[*ast.Unit]bool{}
	rtlLoader := source.NewLoader(rtl.FS, nil)
	if isWindows(opts.Target) {
		// Units nur für Windows (Etappe 28/36: Windows) liegen in rtl/windows/
		rtlLoader.IncludePaths = []string{"windows"}
	}
	var queue []*ast.Ident
	addUses := func(f ast.File) {
		switch f := f.(type) {
		case *ast.Program:
			queue = append(queue, f.Uses...)
		case *ast.Unit:
			queue = append(queue, f.IntfUses...)
			queue = append(queue, f.ImplUses...)
		}
	}
	addUses(file)
	if u, ok := file.(*ast.Unit); ok {
		units[u.Name.Name] = u
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if _, done := units[id.Name]; done || id.Name == "system" {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		name := id.Text + ".pas"
		l, found, isRTL := loader, "", false
		if f, err := loader.Resolve(name, dir); err == nil {
			found = f
		} else if f, err := rtlLoader.Resolve(name, "."); err == nil {
			l, found, isRTL = rtlLoader, f, true
		} else {
			return nil, nil, source.Errorf(id.Pos(), source.ErrFileNotFound, "%s", name)
		}
		lx, err := lexer.New(l, found, source.NewDefines(opts.Defines...))
		if err != nil {
			return nil, nil, err
		}
		forceSwitches(lx, opts)
		f, err := parser.ParseDepth(lx, opts.Limits.MaxDepth)
		if err != nil {
			return nil, nil, err
		}
		*res = addResources(*res, lx, l)
		u, ok := f.(*ast.Unit)
		if !ok {
			return nil, nil, source.Errorf(f.Pos(), source.ErrUnitExpected, "")
		}
		if u.Name.Name != id.Name {
			return nil, nil, source.Errorf(u.Name.Pos(), source.ErrUnitNameMismatch, "%s", u.Name.Text)
		}
		units[id.Name] = u
		if isRTL {
			embedded[u] = true
		}
		addUses(u)
	}
	if u, ok := file.(*ast.Unit); ok {
		delete(units, u.Name.Name)
	}
	return units, embedded, nil
}

// forceSwitches setzt die Schalter, die eine Option der Kommandozeile
// festlegt (Etappe 41): {$O-} für NoOptimize, {$D-} für NoLines, {$R+} für
// RangeChecks; eine Direktive dagegen ist Error 917.
func forceSwitches(lx *lexer.Lexer, opts Options) {
	if opts.NoOptimize {
		lx.Force('O', false, "-noopt")
	}
	if opts.NoLines {
		lx.Force('D', false, "-nolines")
	}
	if opts.RangeChecks {
		lx.Force('R', true, "-rangechecks")
	}
}

// isWindows meldet, ob t ein Windows-Ziel (win32 oder win64) ist.
func isWindows(t Target) bool { return t == TargetWin32 || t == TargetWin64 }

// isLinux meldet, ob t ein Linux-Ziel (linux64 oder linux32) ist.
func isLinux(t Target) bool { return t == TargetLinux64 || t == TargetLinux32 }

// targetName ist der Name des Ziels wie in -target.
func targetName(t Target) string {
	return [...]string{"wasip1", "win32", "win64", "linux64", "linux32"}[t]
}

// isNative meldet, ob t Maschinencode erzeugt (Windows oder Linux).
func isNative(t Target) bool { return t != TargetWASIP1 }

// targetDefines liefert die vordefinierten bedingten Symbole des Ziels:
// WASIP1/CPU32, MSWINDOWS/WIN32/CPU32/CPUX86,
// MSWINDOWS/WIN64/CPU64/CPUX64/CPUX86_64 (Etappen 35, 36) oder
// GNULINUX/LINUX64/CPU64/CPUX64/CPUX86_64 (Etappe 55) bzw.
// GNULINUX/LINUX32/CPU32/CPUX86 (Etappe 57).
func targetDefines(t Target) []string {
	switch t {
	case TargetLinux32:
		return []string{"GNULINUX", "LINUX32", "CPU32", "CPUX86"}
	case TargetLinux64:
		return []string{"GNULINUX", "LINUX64", "CPU64", "CPUX64", "CPUX86_64"}
	case TargetWin32:
		return []string{"MSWINDOWS", "WIN32", "CPU32", "CPUX86"}
	case TargetWin64:
		return []string{"MSWINDOWS", "WIN64", "CPU64", "CPUX64", "CPUX86_64"}
	default:
		return []string{"WASIP1", "CPU32"}
	}
}

// compileWin32 erzeugt aus der IR eine .exe (Etappe 23): x86-Code als
// obj.File, daraus PE32. appType ist CONSOLE, GUI oder leer ({$APPTYPE});
// resources kommen nach .rsrc (Etappe 30).
func compileWin32(m *ir.Module, appType string, opts Options, resources []pe.Resource) (*Result, error) {
	f, err := x86.Generate(m, x86.Options{NoLines: opts.NoLines, NoOptimize: opts.NoOptimize})
	if err != nil {
		return nil, diagnostic(err)
	}
	sub := uint16(pe.SubsystemConsole)
	if appType == "GUI" {
		sub = pe.SubsystemGUI
	}
	exe, err := pe.Write(f, pe.Options{Subsystem: sub, StackReserve: uint64(m.StackSize), Resources: resources})
	if err != nil {
		return nil, err
	}
	return &Result{Exe: exe}, nil
}

// compileWin64 erzeugt aus der IR eine 64-Bit-.exe (Etappe 36): AMD64-Code
// als obj.File, daraus PE32+ samt .pdata.
func compileWin64(m *ir.Module, appType string, opts Options, resources []pe.Resource) (*Result, error) {
	f, err := amd64.Generate(m, amd64.Options{NoLines: opts.NoLines, NoOptimize: opts.NoOptimize})
	if err != nil {
		return nil, diagnostic(err)
	}
	sub := uint16(pe.SubsystemConsole)
	if appType == "GUI" {
		sub = pe.SubsystemGUI
	}
	exe, err := pe.Write(f, pe.Options{PE64: true, Subsystem: sub, StackReserve: uint64(m.StackSize), Resources: resources})
	if err != nil {
		return nil, err
	}
	return &Result{Exe: exe}, nil
}

// compileLinux64 erzeugt aus der IR ein statisches ELF-Programm für
// x86-64 (Etappe 55): AMD64-Code als obj.File, daraus ELF64.
func compileLinux64(m *ir.Module, opts Options) (*Result, error) {
	f, err := amd64.Generate(m, amd64.Options{NoLines: opts.NoLines, NoOptimize: opts.NoOptimize, OS: amd64.Linux})
	if err != nil {
		return nil, diagnostic(err)
	}
	exe, err := elf.Write(f, elf.Options{Class64: true})
	if err != nil {
		return nil, err
	}
	return &Result{Exe: exe}, nil
}

// compileLinux32 erzeugt aus der IR ein statisches ELF-Programm für i386
// (Etappe 57): x86-Code als obj.File, daraus ELF32.
func compileLinux32(m *ir.Module, opts Options) (*Result, error) {
	f, err := x86.Generate(m, x86.Options{NoLines: opts.NoLines, NoOptimize: opts.NoOptimize, OS: x86.Linux})
	if err != nil {
		return nil, diagnostic(err)
	}
	exe, err := elf.Write(f, elf.Options{})
	if err != nil {
		return nil, err
	}
	return &Result{Exe: exe}, nil
}

// parseSystem liest die System-Unit aus rtl.FS. Fehler darin sind Fehler des
// Compilers selbst und werden als interne Fehler gemeldet.
func parseSystem(defines []string) (*ast.Unit, error) {
	lx, err := lexer.New(source.NewLoader(rtl.FS, nil), "system.pas", source.NewDefines(defines...))
	if err != nil {
		return nil, fmt.Errorf("compiler: rtl/system.pas: %w", err)
	}
	f, err := parser.Parse(lx)
	if err != nil {
		return nil, fmt.Errorf("compiler: rtl/system.pas: %w", err)
	}
	return f.(*ast.Unit), nil
}

// diagnostic wandelt interne Compilerfehler in *Diagnostic um.
// targetLayout liefert das Ziel-Layout (Layout64 für win64 und linux64,
// sonst Layout32).
func targetLayout(t Target) *types.Layout {
	if t == TargetWin64 || t == TargetLinux64 {
		return types.Layout64
	}
	return types.Layout32
}

// checkHeapSize prüft heapmin und heapmax aus {$M} gegen die Breite von
// Cardinal des Ziels (Etappe 32): Eine feste Obergrenze gibt es nicht, wie viel
// Heap es wirklich gibt, entscheidet die Laufzeit.
func checkHeapSize(lx *lexer.Lexer, layout *types.Layout) error {
	h, ok := lx.HeapMax()
	if !ok {
		return nil
	}
	max := uint64(math.MaxUint64)
	if layout.PtrSize < 8 {
		max = 1<<(8*layout.PtrSize) - 1
	}
	if h > max || lx.HeapMin() > max {
		return source.Errorf(lx.HeapPos(), source.ErrInvalidDirective, "heap size above %d", max)
	}
	return nil
}

func diagnostic(err error) error {
	var se *source.Error
	if errors.As(err, &se) {
		return &Diagnostic{File: se.Pos.File, Line: se.Pos.Line, Col: se.Pos.Col, Code: se.Code, Msg: se.Msg}
	}
	return err
}
