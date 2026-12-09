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

// TestCompileWin64 übersetzt die Programme der Etappe-36-Teilmenge (ohne
// Gleitkomma und Mengen) für win64 – auch ohne Windows oder Wine64, mit
// und ohne Optimierung.
func TestCompileWin64(t *testing.T) {
	fsys := os.DirFS("testdata")
	subset := []string{
		"win64/erstes.pas",
		"win64/teilmenge.pas",
		"etappe4/hallo.pas",
		"etappe4/halt.pas",
		"etappe4/schleifen.pas",
		"etappe4/prozeduren.pas",
		"etappe4/primzahlsieb.pas",
		"etappe4/case.pas",
		"etappe5/verschachtelt.pas",
		"etappe5/records.pas",
		"etappe5/quicksort.pas",
		"etappe5/liste.pas",
		"etappe5/binbaum.pas",
	}
	for _, c := range subset {
		for _, noOpt := range []bool{false, true} {
			name := strings.TrimSuffix(c, ".pas")
			if noOpt {
				name += "_noopt"
			}
			t.Run(name, func(t *testing.T) {
				res, err := compiler.Compile(t.Context(), c, compiler.Options{
					Target:     compiler.TargetWin64,
					FS:         fsys,
					NoOptimize: noOpt,
				})
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.HasPrefix(res.Exe, []byte("MZ")) {
					t.Errorf("%s: keine PE-Datei", c)
				}
			})
		}
	}
}

// TestProgramsWin64 startet die Programme unter testdata/win64/ nativ unter
// Windows/WSL oder Wine64 und vergleicht Ausgabe und Exit-Code mit *.out.
func TestProgramsWin64(t *testing.T) {
	run := exe64Runner(t)
	fsys := os.DirFS("testdata")
	cases, err := harness{fsys: fsys, win64: true}.cases()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range cases {
		if !strings.HasPrefix(c, "win64/") {
			continue
		}
		base := strings.TrimSuffix(c, ".pas")
		want, err := fs.ReadFile(fsys, base+".out")
		if err != nil {
			continue
		}
		n++
		for _, noOpt := range []bool{false, true} {
			name := base
			if noOpt {
				name += "_noopt"
			}
			t.Run(name, func(t *testing.T) {
				res, err := compiler.Compile(t.Context(), c, compiler.Options{
					Target:     compiler.TargetWin64,
					FS:         fsys,
					NoOptimize: noOpt,
				})
				if err != nil {
					t.Fatal(err)
				}
				got, err := run(t, res.Exe, nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				if got != string(want) {
					t.Errorf("Ausgabe unter win64 weicht ab:\n%s", diff(string(want), got))
				}
			})
		}
	}
	if n == 0 {
		t.Fatal("keine Testprogramme unter testdata/win64/")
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
	return func(t *testing.T, exe, stdin []byte, extra []string) (string, error) {
		dir := filepath.Join(t.TempDir(), "work")
		if err := os.Mkdir(dir, 0o755); err != nil {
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
		cmd.Env = append(os.Environ(), "WINEDEBUG=-all", "TPWA_NOMSGBOX=1", "WSLENV=TPWA_NOMSGBOX")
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
		lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
		if code != 0 && !strings.HasPrefix(lines[len(lines)-1], "Runtime error ") {
			endLine(&out)
			fmt.Fprintf(&out, "[Exit-Code %d]\n", code)
		}
		return out.String(), nil
	}
}
