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

// linuxSkip sind Testprogramme, die unter linux64 und linux32 nicht
// laufen, mit dem Grund (wie win64Skip).
var linuxSkip = map[string]string{
	"etappe6/verzeichnis":    linuxPfade,
	"etappe11/verzeichnisse": linuxPfade,
	"etappe15/fexpand":       linuxPfade,
	"etappe6/parameter":      "ParamStr(0) ist unter Linux der volle Pfad des Programms",
	"etappe17/extern":        hostImports,
	"etappe47/importvar":     hostImports,
	"etappe35/extern_qword":  hostImports,
	"etappe20/gojsimport":    hostImports,
	"etappe20/zielsymbol":    "Zielsymbol WASIP1",
	"etappe15/umgebung":      "DosVersion ist unter Linux die Version des Kernels (Umgebung: linux/umgebung)",
	"etappe42/exec":          "Exec gibt es unter Linux (linux/exec); Runtime error 1 nur unter wasip1",
	"etappe42/diskfree":      "Laufwerk 0 gibt es unter Linux (linux/exec); -1 nur unter wasip1",
}

// hostImports ist der Grund für Programme mit external: unter Linux
// Error 902 (TestCompileLinux64/32 erwarten ihn).
const hostImports = "external mit Test-Importen des Hosts (unter Linux Error 902)"

// linuxPfade ist der Grund für Tests mit absoluten Pfaden: Unter wasip1 ist
// "/" das Verzeichnis des Testfalls, unter Linux die echte Wurzel.
const linuxPfade = "absolute Pfade: unter Linux ist / die Wurzel des Systems"

// linuxName ist der Name des Linux-Ziels.
func linuxName(target compiler.Target) string {
	if target == compiler.TargetLinux32 {
		return "linux32"
	}
	return "linux64"
}

// linuxCases liefert die Testprogramme mit erwarteter Ausgabe für ein
// Linux-Ziel: unter linux64 hat name.linux64.out Vorrang vor name.win64.out
// (Ausgaben, die von der Breite von Integer abhängen, Layout64 wie win64)
// und name.out; unter linux32 name.linux32.out vor name.out (Layout32 wie
// win32 und wasip1).
func linuxCases(t *testing.T, fsys fs.FS, target compiler.Target) (cases []string, want map[string][]byte) {
	all, err := harness{fsys: fsys, target: target}.cases()
	if err != nil {
		t.Fatal(err)
	}
	exts := []string{".linux64.out", ".win64.out", ".out"}
	if target == compiler.TargetLinux32 {
		exts = []string{".linux32.out", ".out"}
	}
	want = map[string][]byte{}
	for _, c := range all {
		base := strings.TrimSuffix(c, ".pas")
		var out []byte
		for _, ext := range exts {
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
func TestCompileLinux64(t *testing.T) { testCompileLinux(t, compiler.TargetLinux64) }

// TestCompileLinux32 ist TestCompileLinux64 für linux32 (Etappe 57).
func TestCompileLinux32(t *testing.T) { testCompileLinux(t, compiler.TargetLinux32) }

func testCompileLinux(t *testing.T, target compiler.Target) {
	fsys := os.DirFS("testdata")
	cases, _ := linuxCases(t, fsys, target)
	for _, c := range cases {
		for _, noOpt := range []bool{false, true} {
			_, err := compiler.Compile(t.Context(), c, compiler.Options{
				Target:     target,
				FS:         fsys,
				NoOptimize: noOpt,
			})
			if linuxSkip[strings.TrimSuffix(c, ".pas")] == hostImports {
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
func TestProgramsLinux64(t *testing.T) { testProgramsLinux(t, compiler.TargetLinux64, false) }

// TestProgramsLinux64NoOpt ist TestProgramsLinux64 ohne Optimierungen.
func TestProgramsLinux64NoOpt(t *testing.T) { testProgramsLinux(t, compiler.TargetLinux64, true) }

// TestProgramsLinux32 ist TestProgramsLinux64 für linux32 (Etappe 57):
// unter linux/386 oder unter linux/amd64 mit IA32-Emulation, sonst
// übersprungen; erwartet wird name.linux32.out bzw. name.out.
func TestProgramsLinux32(t *testing.T) { testProgramsLinux(t, compiler.TargetLinux32, false) }

// TestProgramsLinux32NoOpt ist TestProgramsLinux32 ohne Optimierungen.
func TestProgramsLinux32NoOpt(t *testing.T) { testProgramsLinux(t, compiler.TargetLinux32, true) }

func testProgramsLinux(t *testing.T, target compiler.Target, noOpt bool) {
	needLinux(t, target)
	name := linuxName(target)
	fsys := os.DirFS("testdata")
	cases, want := linuxCases(t, fsys, target)
	if len(cases) == 0 {
		t.Fatal("keine Testprogramme für " + name)
	}
	for _, c := range cases {
		base := strings.TrimSuffix(c, ".pas")
		t.Run(base, func(t *testing.T) {
			t.Parallel()
			if why := linuxSkip[base]; why != "" {
				t.Skip(why)
			}
			res, err := compiler.Compile(t.Context(), c, compiler.Options{
				Target:     target,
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
				t.Errorf("Ausgabe unter %s weicht ab:\n%s", name, diff(string(want[c]), got))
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

// TestLinuxClosedPipe: Ein Programm, dessen Ausgabe in eine geschlossene
// Pipe geht (wie bei "prog | head"), stirbt nicht still an SIGPIPE, sondern
// bekommt einen Schreibfehler und endet mit Runtime error 101 (Exit-Code
// 101; die Meldung geht wie bei TP nach stdout und damit verloren).
func TestLinuxClosedPipe(t *testing.T) {
	forLinux(t, func(t *testing.T, target compiler.Target) {
		testClosedPipe(t, compileLinux(t, target, `program Endlos;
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
`))
	})
}

func testClosedPipe(t *testing.T, exe []byte) {
	path := filepath.Join(t.TempDir(), "prog")
	execMu.Lock()
	err := os.WriteFile(path, exe, 0o755)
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

// compileLinux übersetzt src für ein Linux-Ziel (übersprungen, wo es
// nicht läuft: needLinux).
func compileLinux(t *testing.T, target compiler.Target, src string) []byte {
	t.Helper()
	needLinux(t, target)
	res, err := compiler.Compile(t.Context(), "p.pas", compiler.Options{
		Target: target,
		FS:     fstest.MapFS{"p.pas": {Data: []byte(src)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return res.Exe
}

// forLinux führt f als Teiltest je Linux-Ziel aus (linux64, linux32).
func forLinux(t *testing.T, f func(t *testing.T, target compiler.Target)) {
	for _, target := range []compiler.Target{compiler.TargetLinux64, compiler.TargetLinux32} {
		t.Run(linuxName(target), func(t *testing.T) { f(t, target) })
	}
}

// needLinux überspringt den Test, wenn Programme des Ziels hier nicht
// laufen: linux64 nur unter linux/amd64, linux32 unter linux/386 oder
// unter linux/amd64 mit IA32-Emulation (Probelauf eines kleinen Programms).
func needLinux(t *testing.T, target compiler.Target) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip(linuxName(target) + ": nur unter Linux ausführbar")
	}
	switch {
	case target == compiler.TargetLinux64 && runtime.GOARCH != "amd64":
		t.Skip("linux64: nur unter linux/amd64 ausführbar")
	case target == compiler.TargetLinux32 && runtime.GOARCH != "amd64" && runtime.GOARCH != "386":
		t.Skip("linux32: nur unter linux/386 und linux/amd64 ausführbar")
	case target == compiler.TargetLinux32:
		if err := ia32Probe(); err != nil {
			t.Skip("linux32: " + err.Error())
		}
	}
}

var (
	ia32Once sync.Once
	ia32Err  error
)

// ia32Probe startet einmal ein kleines linux32-Programm; ein Fehler heißt,
// dass der Kernel keine 32-Bit-Programme ausführt (ia32_emulation=0).
func ia32Probe() error {
	ia32Once.Do(func() {
		res, err := compiler.Compile(context.Background(), "p.pas", compiler.Options{
			Target: compiler.TargetLinux32,
			FS:     fstest.MapFS{"p.pas": {Data: []byte("program P;\nbegin\n  Write('ok')\nend.\n")}},
		})
		if err != nil {
			ia32Err = err
			return
		}
		dir, err := os.MkdirTemp("", "ia32-")
		if err != nil {
			ia32Err = err
			return
		}
		defer os.RemoveAll(dir)
		path := filepath.Join(dir, "p")
		execMu.Lock()
		err = os.WriteFile(path, res.Exe, 0o755)
		execMu.Unlock()
		if err != nil {
			ia32Err = err
			return
		}
		cmd := exec.Command(path)
		execMu.Lock()
		out, err := cmd.Output()
		execMu.Unlock()
		if err != nil || string(out) != "ok" {
			ia32Err = fmt.Errorf("32-Bit-Programme laufen nicht (IA32-Emulation?): %v %q", err, out)
		}
	})
	return ia32Err
}
