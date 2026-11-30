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

// win32Skip sind Testprogramme, die unter win32 noch nicht laufen, mit
// dem Grund (Etappe 25: Dateien, Unit Dos, Argumente, Umgebung; Etappe 26:
// Laufzeitfehlermeldungen). Programme mit .args, .env oder einem
// Laufzeitfehler in der .out werden ohnehin übersprungen.
var win32Skip = map[string]string{
	"etappe6/ioresult":       datei,
	"etappe6/textdatei":      datei,
	"etappe6/typdatei":       datei,
	"etappe6/verzeichnis":    datei,
	"etappe6/parameter":      "ParamStr(0) (Etappe 25)",
	"etappe7/datum":          "Unit Dos: Uhr (Etappe 25)",
	"etappe11/dateien":       datei,
	"etappe11/filemode":      datei,
	"etappe11/verzeichnisse": datei,
	"etappe14/datei":         datei,
	"etappe14/ganzzahl16":    datei,
	"etappe15/fattr":         datei,
	"etappe15/fexpand":       datei,
	"etappe15/findfirst":     datei,
	"etappe15/fsearch":       datei,
	"etappe15/ftime":         datei,
	"etappe16/exithalt2":     "Exit-Prozeduren nach Laufzeitfehlern (Etappe 26)",
	"etappe16/exitstumm":     "Exit-Prozeduren nach Laufzeitfehlern (Etappe 26)",
	"etappe17/comp":          datei,
	"etappe17/extern":        "Test-Importe des Hosts (nur wasip1)",
	"etappe20/gojsimport":    "Test-Importe des Hosts (nur wasip1)",
	"etappe20/zielsymbol":    "Zielsymbol WASIP1",
	"etappe22a/textbuf":      datei,
}

const datei = "Dateien und Verzeichnisse (Etappe 25)"

// TestProgramsWin32 übersetzt die Testprogramme unter testdata/ (alle mit
// einer *.out) für das Ziel win32, startet die .exe und vergleicht Ausgabe
// und Exit-Code mit derselben *.out wie unter wasip1. Gestartet wird direkt
// (Windows, WSL mit Interop), sonst mit Wine; ohne beides wird der Test
// übersprungen.
func TestProgramsWin32(t *testing.T) {
	run := exeRunner(t)
	fsys := os.DirFS("testdata")
	cases, err := harness{fsys: fsys}.cases()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range cases {
		base := strings.TrimSuffix(c, ".pas")
		want, err := fs.ReadFile(fsys, base+".out")
		if err != nil {
			continue // Compilerfehler (*.err): keine Ausgabe zu vergleichen
		}
		n++
		t.Run(base, func(t *testing.T) {
			switch {
			case win32Skip[base] != "":
				t.Skip(win32Skip[base])
			case exists(fsys, base+".args"), exists(fsys, base+".env"):
				t.Skip("Argumente und Umgebung (Etappe 25)")
			case strings.Contains(string(want), "Runtime error"):
				t.Skip("Laufzeitfehlermeldung (Etappe 26)")
			}
			res, err := compiler.Compile(t.Context(), c, compiler.Options{Target: compiler.TargetWin32, FS: fsys})
			if err != nil {
				t.Fatal(err)
			}
			in, _ := fs.ReadFile(fsys, base+".in")
			got, err := run(t, res.Exe, in)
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
	cases, err := harness{fsys: fsys}.cases()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		if !exists(fsys, strings.TrimSuffix(c, ".pas")+".out") {
			continue
		}
		if _, err := compiler.Compile(t.Context(), c, compiler.Options{Target: compiler.TargetWin32, FS: fsys}); err != nil {
			t.Errorf("%s: %v", c, err)
		}
	}
}

type runExe func(t *testing.T, exe, stdin []byte) (string, error)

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
	return func(t *testing.T, exe, stdin []byte) (string, error) {
		dir := t.TempDir()
		path := filepath.Join(dir, "prog.exe")
		if err := os.WriteFile(path, exe, 0o755); err != nil {
			return "", err
		}
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
		defer cancel()
		args := append(append([]string{}, exeHow...), path)
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "WINEDEBUG=-all")
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		cmd.Stdin = bytes.NewReader(stdin)
		err := cmd.Run()
		code := 0
		var ee *exec.ExitError
		switch {
		case errors.As(err, &ee):
			code = ee.ExitCode()
		case err != nil:
			return "", err
		}
		if code != 0 {
			endLine(&out)
			fmt.Fprintf(&out, "[Exit-Code %d]\n", code)
		}
		return out.String(), nil
	}
}
