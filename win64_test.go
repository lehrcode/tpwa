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
)

// win64Skip sind Testprogramme, die unter win64 nicht laufen, mit dem
// Grund (wie win32Skip).
var win64Skip = map[string]string{
	"etappe6/verzeichnis":    pfade,
	"etappe11/verzeichnisse": pfade,
	"etappe15/fexpand":       pfade,
	"etappe6/parameter":      "ParamStr(0) ist unter win64 der volle Pfad der .exe",
	"etappe15/umgebung":      "Windows bringt eigene Umgebungsvariablen mit",
	"etappe17/extern":        "Test-Importe des Hosts (nur wasip1)",
	"etappe42/exec":          "Exec gibt es unter win64; Runtime error 1 nur unter wasip1",
	"etappe44/ohnetastatur":  "ohne KEYBOARD_IN liest Windows die Konsole bzw. stdin; Runtime error 1 nur unter wasip1",
	"etappe44/ohnetaste":     "ohne KEYBOARD_IN liest Windows die Konsole bzw. stdin; Runtime error 1 nur unter wasip1",
	"etappe42/diskfree":      "Laufwerke gibt es unter win64; -1 nur unter wasip1",
	"etappe35/extern_qword":  "Test-Importe des Hosts (nur wasip1)",
	"etappe20/gojsimport":    "Test-Importe des Hosts (nur wasip1)",
	"etappe20/zielsymbol":    "Zielsymbol WASIP1",
}

// win64Cases liefert die Testprogramme mit erwarteter Ausgabe für win64
// (ohne Bibliotheken, die es nur unter wasip1 gibt) samt der erwarteten
// Ausgabe: name.win64.out hat Vorrang vor name.out (Etappe 37: Ausgaben,
// die von der Breite von Integer abhängen).
func win64Cases(t *testing.T, fsys fs.FS) (cases []string, want map[string][]byte) {
	all, err := harness{fsys: fsys, target: compiler.TargetWin64}.cases()
	if err != nil {
		t.Fatal(err)
	}
	want = map[string][]byte{}
	for _, c := range all {
		base := strings.TrimSuffix(c, ".pas")
		if exists(fsys, base+".calls") {
			continue
		}
		out, err := fs.ReadFile(fsys, base+".win64.out")
		if err != nil {
			out, err = fs.ReadFile(fsys, base+".out")
		}
		if err != nil {
			continue // Compilerfehler (*.err): keine Ausgabe zu vergleichen
		}
		cases = append(cases, c)
		want[c] = out
	}
	return cases, want
}

// TestCompileWin64 übersetzt alle Testprogramme mit erwarteter Ausgabe für
// win64, mit und ohne Optimierung – auch ohne Windows oder Wine64.
func TestCompileWin64(t *testing.T) {
	fsys := os.DirFS("testdata")
	cases, _ := win64Cases(t, fsys)
	for _, c := range cases {
		for _, noOpt := range []bool{false, true} {
			if _, err := compiler.Compile(t.Context(), c, compiler.Options{
				Target:     compiler.TargetWin64,
				FS:         fsys,
				NoOptimize: noOpt,
			}); err != nil {
				t.Errorf("%s (noopt=%v): %v", c, noOpt, err)
			}
		}
	}
}

// TestProgramsWin64 startet alle Testprogramme nativ unter Windows/WSL oder
// Wine64 und vergleicht Ausgabe und Exit-Code mit name.win64.out bzw.
// name.out (Etappe 37).
func TestProgramsWin64(t *testing.T) { testProgramsWin64(t, false) }

// TestProgramsWin64NoOpt ist TestProgramsWin64 ohne Optimierungen: Die
// Ausgaben müssen dieselben sein.
func TestProgramsWin64NoOpt(t *testing.T) { testProgramsWin64(t, true) }

func testProgramsWin64(t *testing.T, noOpt bool) {
	run := exe64Runner(t)
	fsys := os.DirFS("testdata")
	cases, want := win64Cases(t, fsys)
	if len(cases) == 0 {
		t.Fatal("keine Testprogramme für win64")
	}
	for _, c := range cases {
		base := strings.TrimSuffix(c, ".pas")
		t.Run(base, func(t *testing.T) {
			if why := win64Skip[base]; why != "" {
				t.Skip(why)
			}
			res, err := compiler.Compile(t.Context(), c, compiler.Options{
				Target:     compiler.TargetWin64,
				FS:         fsys,
				NoOptimize: noOpt,
			})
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
			if got != string(want[c]) {
				t.Errorf("Ausgabe unter win64 weicht ab:\n%s", diff(string(want[c]), got))
			}
		})
	}
}

var (
	exe64Once sync.Once
	exe64How  []string
	exe64Why  string
)

// exe64Runner prüft, ob sich eine 64-Bit-.exe hier direkt oder über
// wine64/wine ausführen lässt (mit einem Mini-Programm, das Exit-Code 7 liefert).
func exe64Runner(t *testing.T) runExe {
	exe64Once.Do(func() {
		res, err := compiler.Compile(context.Background(), "p.pas", compiler.Options{
			Target: compiler.TargetWin64,
			FS:     fstest.MapFS{"p.pas": {Data: []byte("program P; begin Halt(7) end.")}},
		})
		if err != nil {
			exe64Why = err.Error()
			return
		}
		dir, err := os.MkdirTemp("", "tpwa-win64-")
		if err != nil {
			exe64Why = err.Error()
			return
		}
		defer os.RemoveAll(dir)
		probe := filepath.Join(dir, "probe.exe")
		if err := os.WriteFile(probe, res.Exe, 0o755); err != nil {
			exe64Why = err.Error()
			return
		}
		try := func(how []string) bool {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			argv := append(append([]string{}, how...), probe)
			cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "WINEDEBUG=-all")
			err := cmd.Run()
			var ee *exec.ExitError
			return errors.As(err, &ee) && ee.ExitCode() == 7
		}
		switch {
		case try(nil):
			exe64How = []string{}
		case try([]string{"wine64"}):
			exe64How = []string{"wine64"}
		case try([]string{"wine"}):
			exe64How = []string{"wine"}
		default:
			exe64Why = "weder direkt (Windows, WSL) noch mit Wine64 ausführbar"
		}
	})
	if exe64How == nil {
		t.Skip("win64: " + exe64Why)
	}
	return func(t *testing.T, exe, stdin []byte, extra, env []string, keys []byte) (string, error) {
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
		args := append(append(append([]string{}, exe64How...), path), extra...)
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		cmd.Dir = dir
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
		lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
		if code != 0 && !strings.HasPrefix(lines[len(lines)-1], "Runtime error ") {
			endLine(&out)
			fmt.Fprintf(&out, "[Exit-Code %d]\n", code)
		}
		return out.String(), nil
	}
}

// TestNoLinesWin64 übersetzt alle Programme, deren erwartete Ausgabe mit
// einem Laufzeitfehler mit Stelle endet, ohne Zeilentabelle (-nolines,
// Etappe 39) und erwartet dieselbe Ausgabe, nur ohne „ at …“.
func TestNoLinesWin64(t *testing.T) {
	run := exe64Runner(t)
	fsys := os.DirFS("testdata")
	cases, want := win64Cases(t, fsys)
	n := 0
	for _, c := range cases {
		base := strings.TrimSuffix(c, ".pas")
		exp, ok := withoutPos(string(want[c]))
		if !ok || win64Skip[base] != "" {
			continue
		}
		n++
		t.Run(base, func(t *testing.T) {
			res, err := compiler.Compile(t.Context(), c, compiler.Options{Target: compiler.TargetWin64, FS: fsys, NoLines: true})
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
			if got != exp {
				t.Errorf("Ausgabe mit -nolines weicht ab:\n%s", diff(exp, got))
			}
		})
	}
	if n == 0 {
		t.Fatal("keine Programme mit Laufzeitfehler")
	}
}

// withoutPos liefert die erwartete Ausgabe ohne die Stelle in der letzten
// Zeile „Runtime error NNN at datei.pas(zeile) in Routine“; ok = false,
// wenn sie nicht so endet.
func withoutPos(out string) (string, bool) {
	body := strings.TrimSuffix(out, "\n")
	i := strings.LastIndex(body, "\n") + 1
	last := body[i:]
	if !strings.HasPrefix(last, "Runtime error ") {
		return "", false
	}
	at := strings.Index(last, " at ")
	if at < 0 {
		return "", false
	}
	return body[:i] + last[:at] + "\n", true
}
