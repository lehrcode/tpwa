package main

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCLI(t *testing.T) {
	dir := t.TempDir()
	prog := filepath.Join(dir, "p.pas")
	if err := os.WriteFile(prog, []byte("program P; begin end.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "fehlt.pas")
	optOn := filepath.Join(dir, "o.pas")
	rangeOff := filepath.Join(dir, "r.pas")
	index := filepath.Join(dir, "index.pas")
	for name, src := range map[string]string{
		optOn:    "{$O+} program O; begin end.\n",
		rangeOff: "program R; {$R-} begin end.\n",
		index:    "program I; var A: array[1..2] of Byte; N: Integer; begin N := 3; A[N] := 1 end.\n",
	} {
		if err := os.WriteFile(name, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		args     []string
		wantCode int
		wantErr  string
	}{
		{nil, 2, "Aufruf:"},
		{[]string{"tanzen"}, 2, "unbekannter Befehl"},
		{[]string{"build"}, 2, "genau eine Quelldatei"},
		{[]string{"build", "-target", "dos", prog}, 2, "unbekanntes Ziel"},
		{[]string{"build", "-target", "gojs", prog}, 2, "unbekanntes Ziel"},
		{[]string{"run", "-target", "gojs", prog}, 2, "unbekanntes Ziel"},
		{[]string{"run", "-target", "win32", prog}, 2, "pascal build -target win32"},
		{[]string{"run", "-target", "win64", prog}, 2, "pascal build -target win64"},
		{[]string{"check", "-target", "linux64", prog}, 0, ""},
		{[]string{"check", "-target", "linux32", prog}, 0, ""},
		{[]string{"check", "-target", "win32", prog}, 0, ""},
		{[]string{"check", "-target", "win64", prog}, 0, ""},
		{[]string{"check", missing}, 1, missing + ": Error 15: File not found"},
		{[]string{"build", missing}, 1, "Error 15"},
		{[]string{"run", missing, "a", "b"}, 1, "Error 15"},
		{[]string{"check", prog}, 0, ""},
		{[]string{"check", "-target", "wasip1", prog}, 0, ""},
		{[]string{"check", "-target", "wasi", prog}, 0, ""},
		{[]string{"run", "-I", dir, "-D", "X", "-stack", "65536", "-nolines", prog}, 0, ""},
		{[]string{"run", "-I", dir, "-D", "X", "-noopt", prog}, 0, ""},
		// Etappe 41: Schalter gegen Optionen
		{[]string{"build", "-noopt", "-o", filepath.Join(dir, "o.wasm"), optOn}, 1, "o.pas(1,1): Error 917: Switch conflict ({$O+} contradicts -noopt)"},
		{[]string{"check", "-rangechecks", rangeOff}, 1, "Error 917: Switch conflict ({$R-} contradicts -rangechecks)"},
		{[]string{"check", rangeOff}, 0, ""},
		{[]string{"run", "-rangechecks", index}, 201, "Runtime error 201 at index.pas(1) in I"},
		{[]string{"run", index}, 0, ""},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), tt.args, strings.NewReader(""), &stdout, &stderr)
		if code != tt.wantCode || !strings.Contains(stderr.String(), tt.wantErr) {
			t.Errorf("pascal %v = %d, stderr %q; want %d, %q", tt.args, code, stderr.String(), tt.wantCode, tt.wantErr)
		}
	}
}

func TestHostFS(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "src", "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "src", "p.pas"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(dir, "src", "lib"))

	root, main, incs, err := hostFS("../p.pas", []string{".", ".."})
	if err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile(os.DirFS(root), main)
	if err != nil || string(data) != "x" {
		t.Fatalf("ReadFile(%q) = %q, %v", main, data, err)
	}
	if got := hostPath(root, main); got != filepath.Join("..", "p.pas") && got != filepath.Join(dir, "src", "p.pas") {
		t.Errorf("hostPath = %q", got)
	}
	if len(incs) != 2 || !fs.ValidPath(incs[0]) || !strings.HasSuffix(incs[0], "src/lib") || !strings.HasSuffix(incs[1], "src") {
		t.Errorf("IncludePaths = %q", incs)
	}
}

func TestCLIRunAndBuild(t *testing.T) {
	dir := t.TempDir()
	prog := filepath.Join(dir, "gruss.pas")
	src := "program Gruss;\nbegin\n  WriteLn('Hallo');\n  Halt(4)\nend.\n"
	if err := os.WriteFile(prog, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), []string{"run", prog}, strings.NewReader(""), &stdout, &stderr)
	if code != 4 || stdout.String() != "Hallo\n" || stderr.Len() != 0 {
		t.Errorf("run = %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	// die Ausgabe landet wie bei go build im aktuellen Verzeichnis
	work := t.TempDir()
	t.Chdir(work)
	code = run(context.Background(), []string{"build", prog}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("build = %d: %s", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "gruss.wasm")); err == nil {
		t.Error("gruss.wasm neben der Quelle statt im aktuellen Verzeichnis")
	}
	wasm, err := os.ReadFile(filepath.Join(work, "gruss.wasm"))
	if err != nil || len(wasm) < 8 || string(wasm[:4]) != "\x00asm" {
		t.Errorf("gruss.wasm: %v, %d Bytes", err, len(wasm))
	}
	// Standard, -target wasip1 und -target wasi erzeugen dasselbe Modul (Etappe 20).
	for _, target := range []string{"wasip1", "wasi"} {
		out := filepath.Join(dir, "gruss"+target+".wasm")
		if code := run(context.Background(), []string{"build", "-target", target, "-o", out, prog},
			strings.NewReader(""), &stdout, &stderr); code != 0 {
			t.Fatalf("build -target %s = %d: %s", target, code, stderr.String())
		}
		got, err := os.ReadFile(out)
		if err != nil || !slices.Equal(got, wasm) {
			t.Errorf("build -target %s: Modul weicht ab (%v, %d vs %d Bytes)", target, err, len(got), len(wasm))
		}
	}
}

func TestProgramEnv(t *testing.T) {
	kolkata := time.Date(2026, 11, 27, 12, 0, 0, 0, time.FixedZone("IST", 330*60))
	got := programEnv([]string{"A=1"}, kolkata)
	if want := []string{"A=1", "UTC_OFFSET_MIN=330"}; !slices.Equal(got, want) {
		t.Errorf("programEnv = %q, want %q", got, want)
	}
	newYork := time.Date(2026, 1, 1, 0, 30, 0, 0, time.FixedZone("EST", -300*60))
	if got := programEnv(nil, newYork); !slices.Equal(got, []string{"UTC_OFFSET_MIN=-300"}) {
		t.Errorf("programEnv = %q", got)
	}
	// schon gesetzt: bleibt, wie es ist
	host := []string{"UTC_OFFSET_MIN=0", "B=2"}
	if got := programEnv(host, kolkata); !slices.Equal(got, host) {
		t.Errorf("programEnv = %q", got)
	}
}

// build -target win32 / win64 schreibt eine .exe (Etappen 23, 36).
func TestBuildWin32(t *testing.T) {
	for _, target := range []string{"win32", "win64"} {
		t.Run(target, func(t *testing.T) {
			dir := t.TempDir()
			prog := filepath.Join(dir, "p.pas")
			if err := os.WriteFile(prog, []byte("program P; begin Halt(3) end.\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			t.Chdir(dir)
			if code := run(context.Background(), []string{"build", "-target", target, prog}, strings.NewReader(""), &stdout, &stderr); code != 0 {
				t.Fatalf("build = %d, %s", code, stderr.String())
			}
			exe, err := os.ReadFile(filepath.Join(dir, "p.exe"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(exe, []byte("MZ")) {
				t.Errorf("p.exe beginnt mit %q", exe[:min(len(exe), 2)])
			}
		})
	}
}

// Ohne -target bestimmt die Endung von -o das Ziel; -target hat Vorrang.
func TestBuildTargetFromExt(t *testing.T) {
	dir := t.TempDir()
	prog := filepath.Join(dir, "p.pas")
	if err := os.WriteFile(prog, []byte("program P; begin end.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		args []string
		want string // Anfang der Datei
	}{
		{[]string{"-o", "a.exe"}, "MZ"},
		{[]string{"-o", "b.EXE"}, "MZ"},
		{[]string{"-o", "c.wasm"}, "\x00asm"},
		{[]string{"-o", "d.bin"}, "\x00asm"},
		{[]string{"-target", "wasip1", "-o", "e.exe"}, "\x00asm"},
		{[]string{"-target", "win32", "-o", "f.wasm"}, "MZ"},
	} {
		out := filepath.Join(dir, tt.args[len(tt.args)-1])
		args := append(append([]string{"build"}, tt.args[:len(tt.args)-1]...), out, prog)
		var stdout, stderr bytes.Buffer
		if code := run(context.Background(), args, strings.NewReader(""), &stdout, &stderr); code != 0 {
			t.Fatalf("%v = %d: %s", tt.args, code, stderr.String())
		}
		data, err := os.ReadFile(out)
		if err != nil || !bytes.HasPrefix(data, []byte(tt.want)) {
			t.Errorf("%v: %v, Anfang %q", tt.args, err, data[:min(len(data), 4)])
		}
	}
}

// pascal run -target linux64 bzw. linux32 startet das ELF direkt (Etappen
// 56, 57), nur unter Linux auf x86-64 (linux32 auch auf i386); sonst ein
// Fehler mit Hinweis auf build.
func TestRunLinux(t *testing.T) {
	for _, target := range []string{"linux64", "linux32"} {
		t.Run(target, func(t *testing.T) { testRunLinux(t, target) })
	}
}

func testRunLinux(t *testing.T, target string) {
	dir := t.TempDir()
	prog := filepath.Join(dir, "gruss.pas")
	src := "program Gruss;\nvar S: string;\nbegin\n  ReadLn(S);\n  WriteLn('Hallo ', S, ' ', ParamCount, ParamStr(2));\n  Halt(4)\nend.\n"
	if err := os.WriteFile(prog, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	can := canRunLinux64
	if target == "linux32" {
		can = canRunLinux32
	}
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), []string{"run", "-target", target, prog, "a", "b"}, strings.NewReader("Welt\n"), &stdout, &stderr)
	if !can {
		if code != 2 || !strings.Contains(stderr.String(), "pascal build -target "+target) {
			t.Errorf("run = %d, stderr %q", code, stderr.String())
		}
		return
	}
	if code == 1 && strings.Contains(stderr.String(), "ia32_emulation") {
		t.Skip(stderr.String())
	}
	if code != 4 || stdout.String() != "Hallo Welt 2b\n" || stderr.Len() != 0 {
		t.Errorf("run = %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	// Laufzeitfehler: Meldung und Exit-Code wie unter wasip1
	stdout.Reset()
	if err := os.WriteFile(prog, []byte("program Gruss;\nvar N: Integer;\nbegin\n  N := 0;\n  WriteLn(1 div N)\nend.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code = run(context.Background(), []string{"run", "-target", target, prog}, strings.NewReader(""), &stdout, &stderr)
	if code != 200 || stdout.String() != "Runtime error 200 at gruss.pas(5) in Gruss\n" {
		t.Errorf("run = %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}
