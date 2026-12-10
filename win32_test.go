package tpwa_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/lehrcode/tpwa/compiler"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"github.com/tetratelabs/wazero/sys"
)

// win32Skip sind Testprogramme, die unter win32 noch nicht laufen, mit
// dem Grund (Etappe 25: Dateien, Unit Dos, Argumente, Umgebung; Etappe 26:
// Laufzeitfehlermeldungen). Argumente (.args) und Umgebung (.env) bekommen
// die Programme wie unter wasip1, die Umgebung zusätzlich zu der geerbten.
var win32Skip = map[string]string{
	"etappe6/verzeichnis":    pfade,
	"etappe11/verzeichnisse": pfade,
	"etappe15/fexpand":       pfade,
	"etappe6/parameter":      "ParamStr(0) ist unter win32 der volle Pfad der .exe",
	"etappe15/umgebung":      "Windows bringt eigene Umgebungsvariablen mit",
	"etappe17/extern":        "Test-Importe des Hosts (nur wasip1)",
	"etappe42/exec":          "Exec gibt es unter win32; Runtime error 1 nur unter wasip1",
	"etappe44/ohnetastatur":  "ohne KEYBOARD_IN liest Windows die Konsole bzw. stdin; Runtime error 1 nur unter wasip1",
	"etappe44/ohnetaste":     "ohne KEYBOARD_IN liest Windows die Konsole bzw. stdin; Runtime error 1 nur unter wasip1",
	"etappe42/diskfree":      "Laufwerke gibt es unter win32; -1 nur unter wasip1",
	"etappe35/extern_qword":  "Test-Importe des Hosts (nur wasip1)",
	"etappe20/gojsimport":    "Test-Importe des Hosts (nur wasip1)",
	"etappe20/zielsymbol":    "Zielsymbol WASIP1",
}

const pfade = "Pfade unter win32 nativ statt im virtuellen Wurzelverzeichnis (Tests in windows/)"

// TestProgramsWin32 übersetzt die Testprogramme unter testdata/ (alle mit
// einer *.out) für das Ziel win32, startet die .exe und vergleicht Ausgabe
// und Exit-Code mit derselben *.out wie unter wasip1. Gestartet wird direkt
// (Windows, WSL mit Interop), sonst mit Wine; ohne beides wird der Test
// übersprungen.
func TestProgramsWin32(t *testing.T) { testProgramsWin32(t, false) }

// TestProgramsWin32NoOpt ist TestProgramsWin32 ohne Optimierungen
// (Etappe 33): Die Ausgaben müssen dieselben sein.
func TestProgramsWin32NoOpt(t *testing.T) { testProgramsWin32(t, true) }

func testProgramsWin32(t *testing.T, noOpt bool) {
	run := exeRunner(t)
	fsys := os.DirFS("testdata")
	cases, err := harness{fsys: fsys, target: compiler.TargetWin32}.cases()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range cases {
		base := strings.TrimSuffix(c, ".pas")
		if exists(fsys, base+".calls") {
			continue // Bibliotheken sind nur für wasip1 (Etappe 31)
		}
		want, err := fs.ReadFile(fsys, base+".out")
		if err != nil {
			continue // Compilerfehler (*.err): keine Ausgabe zu vergleichen
		}
		n++
		t.Run(base, func(t *testing.T) {
			switch {
			case win32Skip[base] != "":
				t.Skip(win32Skip[base])
			}
			res, err := compiler.Compile(t.Context(), c, compiler.Options{Target: compiler.TargetWin32, FS: fsys, NoOptimize: noOpt})
			if err != nil {
				t.Fatal(err)
			}
			in, _ := fs.ReadFile(fsys, base+".in")
			var args []string
			if a, err := fs.ReadFile(fsys, base+".args"); err == nil {
				args = strings.Fields(string(a))
			}
			got, err := run(t, res.Exe, in, args, readEnv(fsys, base+".env"), readKeys(fsys, base))
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("Ausgabe unter win32 weicht ab:\n%s", diff(string(want), got))
			}
		})
	}
	if n == 0 {
		t.Fatal("keine Testprogramme für win32")
	}
}

// TestCompileWin32 übersetzt alle Testprogramme mit *.out für win32, auch
// ohne Windows oder Wine: Der Codegenerator kann jedes davon.
func TestCompileWin32(t *testing.T) {
	fsys := os.DirFS("testdata")
	cases, err := harness{fsys: fsys, target: compiler.TargetWin32}.cases()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		base := strings.TrimSuffix(c, ".pas")
		if !exists(fsys, base+".out") || exists(fsys, base+".calls") {
			continue
		}
		if _, err := compiler.Compile(t.Context(), c, compiler.Options{Target: compiler.TargetWin32, FS: fsys}); err != nil {
			t.Errorf("%s: %v", c, err)
		}
	}
}

// TestErrorsWin32 prüft die Compilerfehler der Programme unter windows/ mit
// einer *.err für das Ziel win32 (Etappe 30: Ressourcen); -update schreibt
// sie neu.
func TestErrorsWin32(t *testing.T) { testErrorsWindows(t, compiler.TargetWin32) }

// TestErrorsWin64 ist TestErrorsWin32 für das Ziel win64, dazu die
// Programme unter win64/ mit einer *.err (Etappe 38).
func TestErrorsWin64(t *testing.T) { testErrorsWindows(t, compiler.TargetWin64) }

func testErrorsWindows(t *testing.T, target compiler.Target) {
	compile := func(ctx context.Context, f string, o compiler.Options) (*compiler.Result, error) {
		o.Target = target
		return compiler.Compile(ctx, f, o)
	}
	h := harness{fsys: os.DirFS("testdata"), dir: "testdata", compile: compile, update: *update, target: target}
	cases, err := h.cases()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range cases {
		base := strings.TrimSuffix(c, ".pas")
		if !(strings.HasPrefix(c, "windows/") || strings.HasPrefix(c, "win64/")) || !exists(h.fsys, base+".err") {
			continue
		}
		n++
		t.Run(base, func(t *testing.T) {
			if err := h.check(t.Context(), c, ""); err != nil {
				t.Error(err)
			}
		})
	}
	if n == 0 {
		t.Fatal("keine Fehlertests unter windows/")
	}
}

// TestResourcesWASI übersetzt das Programm mit Ressourcen für wasip1: Die
// Direktiven sind dort ohne Wirkung (Etappe 30).
func TestResourcesWASI(t *testing.T) {
	h := harness{fsys: os.DirFS("testdata"), compile: compiler.Compile}
	got, kind, err := h.result(t.Context(), "windows/ressourcen.pas", "")
	if err != nil {
		t.Fatal(err)
	}
	if kind != ".out" || got != "keine Ressourcen unter wasip1\n" {
		t.Errorf("%s: %q", kind, got)
	}
}

type runExe func(t *testing.T, exe, stdin []byte, args, env []string, keys []byte) (string, error)

// exeEnv ist die Umgebung einer Test-.exe: die geerbte ohne NO_COLOR (sonst
// fehlen der Unit Crt die Farben, Etappe 43), dazu die festen Einträge und
// env aus name.env. Über WSL kommen nur die in WSLENV genannten Variablen an.
func exeEnv(env []string) []string {
	var out []string
	for _, e := range os.Environ() {
		if name, _, _ := strings.Cut(e, "="); !strings.EqualFold(name, "NO_COLOR") && !strings.EqualFold(name, "WSLENV") {
			out = append(out, e)
		}
	}
	wsl := []string{"TPWA_NOMSGBOX"}
	for _, e := range env {
		name, _, _ := strings.Cut(e, "=")
		wsl = append(wsl, name)
	}
	out = append(out, "WINEDEBUG=-all", "TPWA_NOMSGBOX=1", "WSLENV="+strings.Join(wsl, ":"))
	return append(out, env...)
}

var (
	exeOnce sync.Once
	exeHow  []string // Befehl vor dem Pfad der .exe: leer = direkt, sonst wine
	exeWhy  string   // Grund, wenn keine Ausführung möglich ist
)

// exeRunner findet heraus, wie sich eine .exe hier starten lässt: direkt
// oder mit Wine (geprüft mit einem kleinen Programm mit Exit-Code 7).
func exeRunner(t *testing.T) runExe {
	exeOnce.Do(func() {
		res, err := compiler.Compile(context.Background(), "p.pas", compiler.Options{Target: compiler.TargetWin32,
			FS: fstest.MapFS{"p.pas": {Data: []byte("program P; begin Halt(7) end.")}}})
		if err != nil {
			exeWhy = err.Error()
			return
		}
		dir, err := os.MkdirTemp("", "tpwa-win32-")
		if err != nil {
			exeWhy = err.Error()
			return
		}
		defer os.RemoveAll(dir)
		probe := filepath.Join(dir, "probe.exe")
		if err := os.WriteFile(probe, res.Exe, 0o755); err != nil {
			exeWhy = err.Error()
			return
		}
		try := func(how []string) bool {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			cmd := exec.CommandContext(ctx, append(how, probe)[0], append(how, probe)[1:]...)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "WINEDEBUG=-all")
			err := cmd.Run()
			var ee *exec.ExitError
			return errors.As(err, &ee) && ee.ExitCode() == 7
		}
		switch {
		case try(nil):
			exeHow = []string{}
		case try([]string{"wine"}):
			exeHow = []string{"wine"}
		default:
			exeWhy = "weder direkt (Windows, WSL) noch mit Wine ausführbar"
		}
	})
	if exeHow == nil {
		t.Skip("win32: " + exeWhy)
	}
	return func(t *testing.T, exe, stdin []byte, extra, env []string, keys []byte) (string, error) {
		// die .exe liegt nicht im Arbeitsverzeichnis des Programms
		dir := filepath.Join(t.TempDir(), "work")
		if err := os.Mkdir(dir, 0o755); err != nil {
			return "", err
		}
		// Tastendrücke (name.keys) relativ zum Arbeitsverzeichnis, damit der
		// Pfad unter Windows, WSL und Wine derselbe ist (Etappe 44)
		env, err := withKeys(keys, dir, ".keyboard", env)
		if err != nil {
			return "", err
		}
		path := filepath.Join(filepath.Dir(dir), "prog.exe")
		if err := os.WriteFile(path, exe, 0o755); err != nil {
			return "", err
		}
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
		defer cancel()
		args := append(append(append([]string{}, exeHow...), path), extra...)
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		cmd.Dir = dir
		// keine MessageBox bei Laufzeitfehlern in GUI-Programmen (über WSL
		// weitergereicht mit WSLENV)
		cmd.Env = exeEnv(env)
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		cmd.Stdin = bytes.NewReader(stdin)
		err = cmd.Run()
		code := 0
		var ee *exec.ExitError
		switch {
		case errors.As(err, &ee):
			code = ee.ExitCode()
		case err != nil:
			return "", err
		}
		// wie TestPrograms: nach einer Fehlermeldung steht die Nummer schon
		// in der letzten Zeile
		lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
		if code != 0 && !strings.HasPrefix(lines[len(lines)-1], "Runtime error ") {
			endLine(&out)
			fmt.Fprintf(&out, "[Exit-Code %d]\n", code)
		}
		return out.String(), nil
	}
}

// TestWin32ExeFromWasmCompiler übersetzt einige Programme mit dem Compiler
// als wasip1-Modul (cmd/pascal, ausgeführt mit wazero) und erwartet
// byte-gleiche .exe-Dateien wie nativ (Etappe 26). Dauert einige Sekunden;
// mit -short übersprungen.
func TestWin32ExeFromWasmCompiler(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}
	ctx := t.Context()
	dir := t.TempDir()
	wasmFile := filepath.Join(dir, "pascal.wasm")
	cmd := exec.CommandContext(ctx, "go", "build", "-o", wasmFile, "./cmd/pascal")
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	bin, err := os.ReadFile(wasmFile)
	if err != nil {
		t.Fatal(err)
	}
	rt := wazero.NewRuntime(ctx)
	defer rt.Close(ctx)
	wasi_snapshot_preview1.MustInstantiate(ctx, rt)
	mod, err := rt.CompileModule(ctx, bin)
	if err != nil {
		t.Fatal(err)
	}
	src, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"etappe24/register", "etappe22/figuren", "etappe5/stapel202", "windows/dllaufruf", "etappe15/findfirst", "windows/ressourcen"} {
		var stderr bytes.Buffer
		cfg := wazero.NewModuleConfig().WithStderr(&stderr).
			WithArgs("pascal", "build", "-target", "win32", "-o", "/out/p.exe", "/src/"+p+".pas").
			WithFSConfig(wazero.NewFSConfig().WithReadOnlyDirMount(src, "/src").WithDirMount(dir, "/out"))
		inst, err := rt.InstantiateModule(ctx, mod, cfg)
		var exit *sys.ExitError
		if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 0) {
			t.Fatalf("%s: %v\n%s", p, err, stderr.String())
		}
		if inst != nil {
			inst.Close(ctx)
		}
		got, err := os.ReadFile(filepath.Join(dir, "p.exe"))
		if err != nil {
			t.Fatal(err)
		}
		res, err := compiler.Compile(ctx, p+".pas", compiler.Options{Target: compiler.TargetWin32, FS: os.DirFS("testdata")})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, res.Exe) {
			t.Errorf("%s: .exe aus dem wasip1-Compiler weicht von der nativen ab", p)
		}
	}
}
