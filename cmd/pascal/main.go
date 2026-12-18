// Command pascal übersetzt Turbo-Pascal-Programme nach WebAssembly und führt sie aus.
//
//	pascal build [Optionen] datei.pas        übersetzt nach datei.wasm (im aktuellen Verzeichnis)
//	pascal run   [Optionen] datei.pas [arg…] übersetzt und führt in wazero aus
//	pascal check [Optionen] datei.pas        prüft nur
//	pascal serve [Optionen]                  Compiler-Server (JSON-Zeilen auf stdin/stdout)
//
// Die CLI nutzt die öffentliche API der Pakete compiler und runner, für serve
// zusätzlich internal/compilereq.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/lehrcode/tpwa/compiler"
	"github.com/lehrcode/tpwa/runner"
)

func main() {
	// Strg+C: Farben zurücksetzen (ESC[0m), damit keine Farbe im Terminal
	// hängen bleibt, und beenden. Ein Programm, das gerade auf eine
	// Eingabezeile wartet, wird so sofort beendet; der Raw-Mode der Tastatur
	// lässt Strg+C ein Signal (hostio.go) und endet hier.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	isServe := len(os.Args) > 1 && os.Args[1] == "serve"
	go func() {
		for range sig {
			if nativeRunning.Load() {
				continue // das Programm bekommt Strg+C selbst (runNative)
			}
			if h := activeIO.Load(); h != nil && h.term != nil {
				h.term.Restore()
			}
			if !isServe { // serve schreibt nur JSON-Zeilen nach stdout
				fmt.Fprint(os.Stdout, resetColors)
			}
			os.Exit(130)
		}
	}()
	os.Exit(run(context.Background(), os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// activeIO ist die Ein- und Ausgabe des laufenden Programms, damit der
// Signal-Handler den Raw-Mode beenden kann.
var activeIO atomic.Pointer[hostIO]

// nativeRunning: Ein natives Programm läuft (runNative); Strg+C geht an
// das Programm, pascal wartet auf sein Ende.
var nativeRunning atomic.Bool

// resetColors setzt die ANSI-Attribute zurück und beginnt eine neue Zeile.
const resetColors = "\x1b[0m\n"

const usage = `Aufruf:
  pascal build [Optionen] datei.pas          übersetzt nach WebAssembly
  pascal run   [Optionen] datei.pas [arg...] übersetzt und führt aus (wasip1, unter Linux auch linux64/linux32)
  pascal check [Optionen] datei.pas          prüft nur, erzeugt nichts
  pascal serve [Optionen]                    Compiler-Server: JSON-Zeilen auf stdin/stdout

Optionen mit "pascal <befehl> -h".
`

// run ist die eigentliche CLI; sie liefert den Exit-Code.
func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	cmd, args := args[0], args[1:]
	switch cmd {
	case "serve":
		return serve(ctx, args, stdin, stdout, stderr)
	case "build", "run", "check":
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "pascal: unbekannter Befehl %q\n\n%s", cmd, usage)
		return 2
	}

	fl := flag.NewFlagSet("pascal "+cmd, flag.ContinueOnError)
	fl.SetOutput(stderr)
	var (
		includes, defines stringList
		target            = "wasip1"
		out               string
		stack             int
		noLines, noOpt    bool
		rangeChecks       bool
	)
	fl.Var(&includes, "I", "Suchpfad für Units und {$I} (mehrfach möglich)")
	fl.Var(&defines, "D", "Symbol wie {$DEFINE} setzen (mehrfach möglich)")
	fl.StringVar(&target, "target", target, "Ziel: wasip1, wasi (Alias), win32 oder win64 (.exe, nur build und check) linux64 oder linux32 (ELF, run nur unter Linux auf x86-64, linux32 auch auf i386);\nbei build ohne -target bestimmt die Endung von -o das Ziel (.exe = win32, .wasm = wasip1)")
	if cmd == "build" {
		fl.StringVar(&out, "o", "", "Ausgabedatei (Standard: datei.wasm, datei.exe bzw. datei im aktuellen Verzeichnis)")
	}
	if cmd != "check" {
		fl.IntVar(&stack, "stack", 0, "Größe des Schatten-Stacks in Byte (0 = {$M} oder 1 MB)")
		fl.BoolVar(&noLines, "nolines", false, "ohne Zeilentabelle und Name Section (wie {$D-})")
		fl.BoolVar(&noOpt, "noopt", false, "ohne Optimierungen, zur Fehlersuche im Compiler (wie {$O-})")
	}
	fl.BoolVar(&rangeChecks, "rangechecks", false, "mit Bereichsprüfung, Runtime error 201 (wie {$R+})")
	if err := fl.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fl.NArg() == 0 || (cmd != "run" && fl.NArg() > 1) {
		fmt.Fprintf(stderr, "pascal %s: genau eine Quelldatei erwartet\n", cmd)
		return 2
	}
	mainFile := fl.Arg(0)
	// Ohne -target bestimmt bei build die Endung der Ausgabedatei das Ziel.
	if cmd == "build" && out != "" && !flagSet(fl, "target") {
		switch strings.ToLower(filepath.Ext(out)) {
		case ".exe":
			target = "win32"
		case ".wasm":
			target = "wasip1"
		}
	}

	opts := compiler.Options{Defines: defines, StackSize: stack, NoLines: noLines, NoOptimize: noOpt, RangeChecks: rangeChecks}
	switch target {
	case "wasip1", "wasi":
		opts.Target = compiler.TargetWASIP1
	case "win32", "win64", "linux64", "linux32":
		if cmd == "run" && !(target == "linux64" && canRunLinux64 || target == "linux32" && canRunLinux32) {
			fmt.Fprintf(stderr, "pascal: run kann das Ziel %s nicht ausführen; mit pascal build -target %s bauen und das Programm direkt starten\n", target, target)
			return 2
		}
		switch target {
		case "win64":
			opts.Target = compiler.TargetWin64
		case "linux64":
			opts.Target = compiler.TargetLinux64
		case "linux32":
			opts.Target = compiler.TargetLinux32
		default:
			opts.Target = compiler.TargetWin32
		}
	default:
		fmt.Fprintf(stderr, "pascal: unbekanntes Ziel %q (wasip1, wasi, win32, win64, linux64 oder linux32)\n", target)
		return 2
	}
	root, fsMain, fsIncludes, err := hostFS(mainFile, includes)
	if err != nil {
		fmt.Fprintln(stderr, "pascal:", err)
		return 1
	}
	opts.FS, opts.IncludePaths = os.DirFS(root), fsIncludes

	if cmd == "check" {
		if err := compiler.Check(ctx, fsMain, opts); err != nil {
			printCompileError(stderr, err, root)
			return 1
		}
		return 0
	}

	res, err := compiler.Compile(ctx, fsMain, opts)
	if err != nil {
		printCompileError(stderr, err, root)
		return 1
	}

	if cmd == "build" {
		data, ext := res.Wasm, ".wasm"
		switch opts.Target {
		case compiler.TargetWin32, compiler.TargetWin64:
			data, ext = res.Exe, ".exe"
		case compiler.TargetLinux64, compiler.TargetLinux32:
			data, ext = res.Exe, "" // Linux-Programme ohne Endung
		}
		if out == "" {
			// wie go build: ins aktuelle Verzeichnis, nicht neben die Quelle
			base := filepath.Base(mainFile)
			out = strings.TrimSuffix(base, filepath.Ext(base)) + ext
		}
		if err := os.WriteFile(out, data, 0o755); err != nil {
			fmt.Fprintln(stderr, "pascal:", err)
			return 1
		}
		return 0
	}

	// run
	progName := strings.TrimSuffix(filepath.Base(mainFile), filepath.Ext(mainFile))
	if opts.Target == compiler.TargetLinux64 || opts.Target == compiler.TargetLinux32 {
		return runNative(ctx, res.Exe, progName, fl.Args()[1:], stdin, stdout, stderr)
	}
	hio := newHostIO(stdin)
	activeIO.Store(hio)
	defer func() {
		hio.restore()
		activeIO.Store(nil)
	}()
	progArgs := append([]string{progName}, fl.Args()[1:]...)
	code, err := runner.Run(ctx, res.Wasm, runner.Options{
		Args:     progArgs,
		Stdin:    hio.stdin(),
		Stdout:   stdout,
		Stderr:   stderr,
		Dirs:     map[string]string{"/": "."},
		Env:      programEnv(os.Environ(), time.Now()),
		Keyboard: hio,
	})
	hio.restore()
	if err != nil {
		fmt.Fprintln(stderr, err)
		if code == 0 {
			code = 1
		}
	}
	return code
}

// canRunLinux64: pascal run kann linux64-Programme direkt starten.
const canRunLinux64 = runtime.GOOS == "linux" && runtime.GOARCH == "amd64"

// canRunLinux32: pascal run kann linux32-Programme direkt starten (unter
// x86-64 nur mit der IA32-Emulation des Kernels, Etappe 57).
const canRunLinux32 = runtime.GOOS == "linux" && (runtime.GOARCH == "amd64" || runtime.GOARCH == "386")

// runNative startet ein natives Programm (linux64 und linux32, Etappen 56
// und 57) aus einem
// temporären Verzeichnis unter dem Namen der Quelle, mit stdin, stdout,
// stderr und der Umgebung von pascal; Terminal, Tastatur und Ortszeit
// regelt das Programm selbst. Exit-Code wie in der Shell (Signal: 128 +
// Nummer).
func runNative(ctx context.Context, exe []byte, name string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	dir, err := os.MkdirTemp("", "pascal-run-")
	if err != nil {
		fmt.Fprintln(stderr, "pascal:", err)
		return 1
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, exe, 0o755); err != nil {
		fmt.Fprintln(stderr, "pascal:", err)
		return 1
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	nativeRunning.Store(true)
	defer nativeRunning.Store(false)
	err = cmd.Run()
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee):
		if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return 128 + int(ws.Signal())
		}
		return ee.ExitCode()
	case errors.Is(err, syscall.ENOEXEC):
		fmt.Fprintln(stderr, "pascal:", err, "(32-Bit-Programme brauchen die IA32-Emulation des Kernels, ia32_emulation=1)")
		return 1
	case err != nil:
		fmt.Fprintln(stderr, "pascal:", err)
		return 1
	}
	return 0
}

// flagSet meldet, ob die Option name auf der Kommandozeile stand.
func flagSet(fl *flag.FlagSet, name string) bool {
	set := false
	fl.Visit(func(f *flag.Flag) { set = set || f.Name == name })
	return set
}

// programEnv ist die Umgebung für "pascal run": die des Hosts, wie bei einem
// nativen Programm, dazu UTC_OFFSET_MIN (Minuten östlich von UTC) für
// die Ortszeit der Unit Dos, wenn die Variable nicht schon gesetzt ist.
func programEnv(host []string, now time.Time) []string {
	for _, kv := range host {
		if strings.HasPrefix(kv, "UTC_OFFSET_MIN=") {
			return host
		}
	}
	_, offset := now.Zone()
	return append(append([]string{}, host...), "UTC_OFFSET_MIN="+strconv.Itoa(offset/60))
}

// hostFS bildet Hostpfade auf ein fs.FS ab. Weil Units und Includes auch über
// "../" erreichbar sein können, ist die Wurzel das Laufwerk bzw. "/" und alle
// Pfade werden absolut, aber ohne führenden Trenner übergeben.
func hostFS(mainFile string, includes []string) (root, fsMain string, fsIncludes []string, err error) {
	abs, err := filepath.Abs(mainFile)
	if err != nil {
		return "", "", nil, err
	}
	root = filepath.VolumeName(abs) + string(filepath.Separator)
	rel := func(p string) (string, error) {
		a, err := filepath.Abs(p)
		if err != nil {
			return "", err
		}
		r, err := filepath.Rel(root, a)
		if err != nil {
			return "", err
		}
		return filepath.ToSlash(r), nil
	}
	if fsMain, err = rel(mainFile); err != nil {
		return "", "", nil, err
	}
	for _, inc := range includes {
		r, err := rel(inc)
		if err != nil {
			return "", "", nil, err
		}
		fsIncludes = append(fsIncludes, r)
	}
	return root, fsMain, fsIncludes, nil
}

// printCompileError gibt einen Compilerfehler aus. Dateinamen in Diagnosen
// werden aus der fs.FS-Form wieder zu Pfaden relativ zum Arbeitsverzeichnis.
func printCompileError(w io.Writer, err error, root string) {
	var d *compiler.Diagnostic
	if errors.As(err, &d) {
		d.File = hostPath(root, d.File)
	}
	fmt.Fprintln(w, err)
}

func hostPath(root, fsPath string) string {
	abs := filepath.Join(root, filepath.FromSlash(fsPath))
	if wd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(wd, abs); err == nil && !strings.HasPrefix(rel, "..") {
			return rel
		}
	}
	return abs
}

// stringList ist ein wiederholbarer Kommandozeilenparameter.
type stringList []string

func (s *stringList) String() string     { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error { *s = append(*s, v); return nil }
