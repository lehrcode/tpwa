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

// win32Dirs sind die Testprogramme, die der win32-Codegenerator schon kann
// (Etappe 23: Teilmenge; Etappe 24 nimmt alle dazu).
var win32Dirs = []string{"etappe23"}

// TestProgramsWin32 übersetzt die Testprogramme aus win32Dirs für das Ziel
// win32, startet die .exe und vergleicht Ausgabe und Exit-Code mit derselben
// *.out wie unter wasip1. Gestartet wird direkt (Windows, WSL mit Interop),
// sonst mit Wine; ohne beides wird der Test übersprungen.
func TestProgramsWin32(t *testing.T) {
	run := exeRunner(t)
	fsys := os.DirFS("testdata")
	var cases []string
	for _, dir := range win32Dirs {
		matches, err := fs.Glob(fsys, dir+"/*.pas")
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range matches {
			if exists(fsys, strings.TrimSuffix(m, ".pas")+".out") {
				cases = append(cases, m)
			}
		}
	}
	if len(cases) == 0 {
		t.Fatal("keine Testprogramme für win32")
	}
	for _, c := range cases {
		t.Run(strings.TrimSuffix(c, ".pas"), func(t *testing.T) {
			res, err := compiler.Compile(t.Context(), c, compiler.Options{Target: compiler.TargetWin32, FS: fsys})
			if err != nil {
				t.Fatal(err)
			}
			want, err := fs.ReadFile(fsys, strings.TrimSuffix(c, ".pas")+".out")
			if err != nil {
				t.Fatal(err)
			}
			got, err := run(t, res.Exe)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("Ausgabe unter win32 weicht ab:\n%s", diff(string(want), got))
			}
		})
	}
}

type runExe func(t *testing.T, exe []byte) (string, error)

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
	return func(t *testing.T, exe []byte) (string, error) {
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
