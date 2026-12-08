package runner

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"github.com/tetratelabs/wazero/sys"
)

// ExitError meldet, dass eine Bibliothek über Halt (oder eine Exit-Prozedur
// nach einem unterdrückten Laufzeitfehler) mit Code beendet wurde (Etappe 31).
// Die Instanz ist danach nicht mehr benutzbar.
type ExitError struct {
	// Code ist der Exit-Code aus Halt bzw. ExitCode.
	Code int
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("runner: Bibliothek beendet (Exit-Code %d)", e.Code)
}

// Wert-Helfer für Library.Call, damit Aufrufer wazero/api nicht importieren
// müssen.

// EncodeI32 kodiert einen int32-Wert für Library.Call.
func EncodeI32(v int32) uint64 { return api.EncodeI32(v) }

// DecodeI32 dekodiert einen int32-Wert aus dem Ergebnis von Library.Call.
func DecodeI32(v uint64) int32 { return api.DecodeI32(v) }

// EncodeU32 kodiert einen uint32-Wert für Library.Call.
func EncodeU32(v uint32) uint64 { return api.EncodeU32(v) }

// DecodeU32 dekodiert einen uint32-Wert aus dem Ergebnis von Library.Call.
func DecodeU32(v uint64) uint32 { return api.DecodeU32(v) }

// EncodeI64 kodiert einen int64-Wert für Library.Call.
func EncodeI64(v int64) uint64 { return uint64(v) }

// DecodeI64 dekodiert einen int64-Wert aus dem Ergebnis von Library.Call.
func DecodeI64(v uint64) int64 { return int64(v) }

// EncodeF32 kodiert einen float32-Wert für Library.Call.
func EncodeF32(v float32) uint64 { return api.EncodeF32(v) }

// DecodeF32 dekodiert einen float32-Wert aus dem Ergebnis von Library.Call.
func DecodeF32(v uint64) float32 { return api.DecodeF32(v) }

// EncodeF64 kodiert einen float64-Wert für Library.Call.
func EncodeF64(v float64) uint64 { return api.EncodeF64(v) }

// DecodeF64 dekodiert einen float64-Wert aus dem Ergebnis von Library.Call.
func DecodeF64(v uint64) float64 { return api.DecodeF64(v) }

// Library ist eine geladene Pascal-Bibliothek (WASI-Reactor, Etappe 31).
//
// Eine Library hat genau eine WASM-Instanz mit einem linearen Speicher und ist
// nicht für gleichzeitige oder re-entrante Aufrufe gedacht (etwa aus einem
// Options.Imports-Callback zurück in Call). Ein Mutex schützt Call und Close
// vor Datenrennen. Nach Gebrauch muss Close aufgerufen werden.
type Library struct {
	mu      sync.Mutex
	rt      wazero.Runtime
	mod     api.Module
	wasm    []byte
	exports []string
	closed  bool
	dead    bool
}

// Load instanziiert eine mit compiler.TargetWASIP1 erzeugte Bibliothek
// (WASI-Reactor) und ruft einmalig _initialize auf. Ein Modul ohne _initialize
// (also ein Programm) ist ein Fehler. Fehler aus _initialize (Halt oder
// Laufzeitfehler) schließen die Instanz und kommen als *ExitError bzw.
// *RuntimeError zurück.
func Load(ctx context.Context, wasm []byte, opts Options) (lib *Library, err error) {
	defer func() {
		if r := recover(); r != nil {
			lib, err = nil, fmt.Errorf("runner: interner Fehler: %v", r)
		}
	}()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Runtime mit WithCloseOnContextDone, damit Abbruch eines Call-Context
	// einen laufenden Aufruf beendet; ein nach erfolgreichem Load abgelaufener
	// Load-Context schließt die Instanz nicht (wazero überwacht nur den ctx
	// laufender Aufrufe).
	rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithCloseOnContextDone(true))
	keep := false
	defer func() {
		if !keep {
			rt.Close(context.WithoutCancel(ctx))
		}
	}()

	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		return nil, fmt.Errorf("runner: WASI: %w", err)
	}
	compiled, err := rt.CompileModule(ctx, wasm)
	if err != nil {
		return nil, fmt.Errorf("runner: %w", err)
	}
	if err := instantiateImports(ctx, rt, compiled, opts.Imports); err != nil {
		return nil, err
	}
	// _initialize selbst aufrufen, damit bei einem Trap darin __rt_code/__rt_pos lesbar
	// bleibt und _exit laufen kann.
	cfg := newModuleConfig(opts)
	mod, err := rt.InstantiateModule(ctx, compiled, cfg.WithStartFunctions())
	if err != nil {
		return nil, fmt.Errorf("runner: %w", err)
	}
	if mod.ExportedFunction("_start") != nil {
		return nil, errors.New("runner: Modul ist ein Programm (_start); runner.Run verwenden")
	}
	initFn := mod.ExportedFunction("_initialize")
	if initFn == nil {
		return nil, errors.New("runner: Modul exportiert kein _initialize")
	}

	var exports []string
	for name := range compiled.ExportedFunctions() {
		if !strings.HasPrefix(name, "_") {
			exports = append(exports, name)
		}
	}
	sort.Strings(exports)

	wasmCopy := append([]byte(nil), wasm...)
	if _, err := initFn.Call(ctx); err != nil {
		return nil, libraryCallError(ctx, mod, wasmCopy, err)
	}

	keep = true
	return &Library{rt: rt, mod: mod, wasm: wasmCopy, exports: exports}, nil
}

// Call ruft die exportierte Routine name mit args auf und liefert die
// WASM-Ergebniswerte (leer bei Prozeduren, sonst ein Wert). Werte lassen sich
// mit EncodeI32/DecodeI32, EncodeF64/DecodeF64 usw. umwandeln.
//
// Interne Exporte (mit "_" am Anfang), unbekannte Namen, falsche Argumentzahl
// sowie Aufrufe nach Close, Halt oder einem Laufzeitfehler liefern einen
// Fehler. Endet der Aufruf mit Halt (auch Halt(0)) oder einem durch ExitProc
// unterdrückten Laufzeitfehler, kommt *ExitError zurück; bei einem
// Laufzeitfehler *RuntimeError. Die Instanz ist danach nicht mehr benutzbar.
func (l *Library) Call(ctx context.Context, name string, args ...uint64) (res []uint64, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, fmt.Errorf("runner: interner Fehler: %v", r)
		}
	}()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return nil, errors.New("runner: Bibliothek ist geschlossen")
	}
	if l.dead {
		return nil, errors.New("runner: Bibliothek wurde beendet")
	}
	if strings.HasPrefix(name, "_") {
		return nil, fmt.Errorf("runner: interner Export %q darf nicht direkt aufgerufen werden", name)
	}
	fn := l.mod.ExportedFunction(name)
	if fn == nil {
		return nil, fmt.Errorf("runner: Export %q nicht gefunden", name)
	}
	if got, want := len(args), len(fn.Definition().ParamTypes()); got != want {
		return nil, fmt.Errorf("runner: Export %q erwartet %d Argumente, erhalten: %d", name, want, got)
	}
	res, err = fn.Call(ctx, args...)
	if err == nil {
		return res, nil
	}
	l.dead = true
	cerr := libraryCallError(ctx, l.mod, l.wasm, err)
	_ = l.rt.Close(context.WithoutCancel(ctx))
	return nil, cerr
}

// Memory liefert den linearen Speicher der Bibliothek.
func (l *Library) Memory() Memory {
	return memory{l.mod.Memory()}
}

// Exports liefert die Namen aller exportierten Pascal-Routinen (ohne interne
// Exporte wie memory, _initialize, _exit, __rt_code oder __rt_pos), alphabetisch sortiert.
func (l *Library) Exports() []string {
	return append([]string(nil), l.exports...)
}

// Close schließt die Bibliothek und gibt ihre Ressourcen frei. Mehrfache
// Aufrufe sind folgenlos. Exit-Prozeduren laufen bei Close nicht (WASI-Reactor
// kennt kein _finalize).
func (l *Library) Close(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return nil
	}
	l.closed = true
	return l.rt.Close(ctx)
}

// libraryCallError übersetzt einen Fehler aus _initialize oder einem Export-
// Aufruf in ctx.Err(), *ExitError oder *RuntimeError (nach _exit).
func libraryCallError(ctx context.Context, mod api.Module, wasm []byte, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	var exitErr *sys.ExitError
	if errors.As(err, &exitErr) {
		return &ExitError{Code: int(exitErr.ExitCode())}
	}
	rte := runtimeError(mod, wasm, err)
	if rte == nil {
		return fmt.Errorf("runner: %w", err)
	}
	code, rerr := errorExit(ctx, mod, wasm, rte)
	if rerr != nil {
		return rerr
	}
	return &ExitError{Code: code}
}
