package tpwa_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/lehrcode/tpwa/compiler"
)

// linux64Skip sind Testprogramme, die unter linux64 nicht laufen, mit dem
// Grund (wie win64Skip).
var linux64Skip = map[string]string{
	"etappe6/verzeichnis":    linuxPfade,
	"etappe11/verzeichnisse": linuxPfade,
	"etappe15/fexpand":       linuxPfade,
	"etappe6/parameter":      "ParamStr(0) ist unter linux64 der volle Pfad des Programms",
	"etappe17/extern":        hostImports,
	"etappe47/importvar":     hostImports,
	"etappe35/extern_qword":  hostImports,
	"etappe20/gojsimport":    hostImports,
	"etappe20/zielsymbol":    "Zielsymbol WASIP1",
	"etappe15/umgebung":      "DosVersion ist unter linux64 die Version des Kernels (Umgebung: linux/umgebung)",
	"etappe42/exec":          "Exec gibt es unter linux64 (linux/exec); Runtime error 1 nur unter wasip1",
	"etappe42/diskfree":      "Laufwerk 0 gibt es unter linux64 (linux/exec); -1 nur unter wasip1",
}

// hostImports ist der Grund für Programme mit external: unter linux64
// Error 902 (TestCompileLinux64 erwartet ihn).
const hostImports = "external mit Test-Importen des Hosts (unter linux64 Error 902)"

// linuxPfade ist der Grund für Tests mit absoluten Pfaden: Unter wasip1 ist
// "/" das Verzeichnis des Testfalls, unter Linux die echte Wurzel.
const linuxPfade = "absolute Pfade: unter linux64 ist / die Wurzel des Systems"

// linux64Cases liefert die Testprogramme mit erwarteter Ausgabe für linux64:
// name.linux64.out hat Vorrang vor name.win64.out (Ausgaben, die von der
// Breite von Integer abhängen, Layout64 wie win64) und name.out.
func linux64Cases(t *testing.T, fsys fs.FS) (cases []string, want map[string][]byte) {
	all, err := harness{fsys: fsys, target: compiler.TargetLinux64}.cases()
	if err != nil {
		t.Fatal(err)
	}
	want = map[string][]byte{}
	for _, c := range all {
		base := strings.TrimSuffix(c, ".pas")
		var out []byte
		for _, ext := range []string{".linux64.out", ".win64.out", ".out"} {
			if out, err = fs.ReadFile(fsys, base+ext); err == nil {
				break
			}
		}
		if err != nil {
			continue // Compilerfehler (*.err): keine Ausgabe zu vergleichen
		}
		cases = append(cases, c)
		want[c] = out
	}
	return cases, want
}

// TestCompileLinux64 übersetzt alle Testprogramme mit erwarteter Ausgabe
// für linux64, mit und ohne Optimierung – auf jedem Rechner.
func TestCompileLinux64(t *testing.T) {
	fsys := os.DirFS("testdata")
	cases, _ := linux64Cases(t, fsys)
	for _, c := range cases {
		for _, noOpt := range []bool{false, true} {
			_, err := compiler.Compile(t.Context(), c, compiler.Options{
				Target:     compiler.TargetLinux64,
				FS:         fsys,
				NoOptimize: noOpt,
			})
			if linux64Skip[strings.TrimSuffix(c, ".pas")] == hostImports {
				var d *compiler.Diagnostic
				if !errors.As(err, &d) || d.Code != 902 {
					t.Errorf("%s: %v, erwartet Error 902", c, err)
				}
			} else if err != nil {
				t.Errorf("%s (noopt=%v): %v", c, noOpt, err)
			}
		}
	}
}

// TestProgramsLinux64 startet alle Testprogramme als ELF (nur unter
// linux/amd64) und vergleicht Ausgabe und Exit-Code mit name.linux64.out,
// name.win64.out bzw. name.out (Etappe 55).
func TestProgramsLinux64(t *testing.T) { testProgramsLinux64(t, false) }

// TestProgramsLinux64NoOpt ist TestProgramsLinux64 ohne Optimierungen.
func TestProgramsLinux64NoOpt(t *testing.T) { testProgramsLinux64(t, true) }

func testProgramsLinux64(t *testing.T, noOpt bool) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("linux64: nur unter linux/amd64 ausführbar")
	}
	fsys := os.DirFS("testdata")
	cases, want := linux64Cases(t, fsys)
	if len(cases) == 0 {
		t.Fatal("keine Testprogramme für linux64")
	}
	for _, c := range cases {
		base := strings.TrimSuffix(c, ".pas")
		t.Run(base, func(t *testing.T) {
			t.Parallel()
			if why := linux64Skip[base]; why != "" {
				t.Skip(why)
			}
			res, err := compiler.Compile(t.Context(), c, compiler.Options{
				Target:     compiler.TargetLinux64,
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
			got, err := runELF(t, res.Exe, in, args, readEnv(fsys, base+".env"), readKeys(fsys, base))
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want[c]) {
				t.Errorf("Ausgabe unter linux64 weicht ab:\n%s", diff(string(want[c]), got))
			}
		})
	}
}

// execMu trennt das Schreiben der Programme vom Starten (runELF).
var execMu sync.Mutex

// runELF startet ein Linux-Programm in einem leeren Arbeitsverzeichnis mit
// genau der Umgebung env (wie unter wasip1, ohne die des Testlaufs) und
// liefert stdout und stderr samt "[Exit-Code N]" wie der Harness.
func runELF(t *testing.T, exe, stdin []byte, args, env []string, keys []byte) (string, error) {
	dir := filepath.Join(t.TempDir(), "work")
	if err := os.Mkdir(dir, 0o755); err != nil {
		return "", err
	}
	env, err := withKeys(keys, dir, ".keyboard", env)
	if err != nil {
		return "", err
	}
	path := filepath.Join(filepath.Dir(dir), "prog")
	// Schreiben und Starten nie gleichzeitig: Ein fork aus einem anderen
	// Testfall erbte sonst die zum Schreiben offene Datei, und execve
	// scheiterte mit ETXTBSY.
	execMu.Lock()
	err = os.WriteFile(path, exe, 0o755)
	execMu.Unlock()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	cmd.Env = append([]string{}, env...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	cmd.Stdin = bytes.NewReader(stdin)
	execMu.Lock()
	err = cmd.Start()
	execMu.Unlock()
	if err == nil {
		err = cmd.Wait()
	}
	code := 0
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee):
		code = ee.ExitCode()
		if code < 0 {
			return "", fmt.Errorf("Programm abgebrochen: %v\n%s", err, out.String())
		}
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

// TestLinux64ClosedPipe: Ein Programm, dessen Ausgabe in eine geschlossene
// Pipe geht (wie bei "prog | head"), stirbt nicht still an SIGPIPE, sondern
// bekommt einen Schreibfehler und endet mit Runtime error 101 (Exit-Code
// 101; die Meldung geht wie bei TP nach stdout und damit verloren).
func TestLinux64ClosedPipe(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("linux64: nur unter linux/amd64 ausführbar")
	}
	res, err := compiler.Compile(t.Context(), "p.pas", compiler.Options{
		Target: compiler.TargetLinux64,
		FS: fstest.MapFS{"p.pas": {Data: []byte(`program Endlos;
var
  I: LongInt;
begin
  I := 0;
  while True do
  begin
    Inc(I);
    WriteLn('Zeile ', I)
  end
end.
`)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "prog")
	execMu.Lock()
	err = os.WriteFile(path, res.Exe, 0o755)
	execMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, path)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	execMu.Lock()
	err = cmd.Start()
	execMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	head := make([]byte, 64)
	if _, err := io.ReadFull(out, head); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(head), "Zeile 1\nZeile 2\n") {
		t.Errorf("Anfang der Ausgabe %q", head)
	}
	out.Close()
	err = cmd.Wait()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 101 {
		t.Errorf("Ende: %v, erwartet Exit-Code 101", err)
	}
}

// compileLinux64 übersetzt src für linux64 (nur unter linux/amd64, sonst
// übersprungen).
func compileLinux64(t *testing.T, src string) []byte {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("linux64: nur unter linux/amd64 ausführbar")
	}
	res, err := compiler.Compile(t.Context(), "p.pas", compiler.Options{
		Target: compiler.TargetLinux64,
		FS:     fstest.MapFS{"p.pas": {Data: []byte(src)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return res.Exe
}
