package runner_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/lehrcode/tpwa/compiler"
	"github.com/lehrcode/tpwa/runner"
)

// compileTest übersetzt src für das Ziel wasip1.
func compileTest(t *testing.T, name, src string) *compiler.Result {
	t.Helper()
	res, err := compiler.Compile(context.Background(), name, compiler.Options{
		FS: fstest.MapFS{name: {Data: []byte(src)}},
	})
	if err != nil {
		t.Fatalf("Compile(%s): %v", name, err)
	}
	return res
}

// slowKeys liefert keys, meldet aber erst nach wait Abfragen von Ready
// eine Taste (wie ein Mensch, der erst später tippt).
type slowKeys struct {
	keys []byte
	wait int
}

func (k *slowKeys) Ready() bool {
	if k.wait > 0 {
		k.wait--
		return false
	}
	return true
}

func (k *slowKeys) Read(p []byte) (int, error) {
	k.wait = 0
	if len(k.keys) == 0 {
		return 0, io.EOF
	}
	n := copy(p[:1], k.keys) // eine Taste je Read wie ein Terminal
	k.keys = k.keys[n:]
	return n, nil
}

const keyboardProg = `program Tasten;
uses Crt;
var
  N: Integer;
  W: WideChar;
  F: Text;
  E: Integer;
begin
  N := 0;
  while not KeyPressed do
    Inc(N);
  WriteLn('gewartet: ', N);
  Write(Ord(ReadKey), ' ');
  W := ReadKey;
  Write(Ord(W), ' ');
  WriteLn(Ord(ReadKey), ' ', Ord(ReadKey), ' ', KeyPressed);
  {$I-}
  Assign(F, 'gibt-es-nicht.txt');
  Reset(F);
  E := IOResult;
  WriteLn('Reset: ', E)
end.
`

func TestRunKeyboard(t *testing.T) {
	res := compileTest(t, "tasten.pas", keyboardProg)
	for _, tc := range []struct {
		name string
		dirs map[string]string
	}{
		{"ohne Dirs", nil},
		{"mit Wurzel", map[string]string{"/": t.TempDir()}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			_, err := runner.Run(context.Background(), res.Wasm, runner.Options{
				Stdout:   &out,
				Dirs:     tc.dirs,
				Keyboard: &slowKeys{keys: []byte("a\xc3\xa4\x7f"), wait: 3},
			})
			if err != nil {
				t.Fatal(err)
			}
			want := "gewartet: 3\n97 228 8 26 TRUE\nReset: 2\n"
			if out.String() != want {
				t.Errorf("Ausgabe = %q, want %q", out.String(), want)
			}
		})
	}
}

// TestRunKeyboardEnv prüft, dass ein KEYBOARD_IN aus Env Vorrang hat und
// die Tastatur in keinem Verzeichnis erscheint.
func TestRunKeyboardEnv(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tasten.keys"), []byte("xy"), 0o644); err != nil {
		t.Fatal(err)
	}
	res := compileTest(t, "env.pas", `program Env;
uses Crt, Dos;
var
  S: SearchRec;
begin
  Write(ReadKey, ReadKey, ' ');
  FindFirst('/*', AnyFile, S);
  while DosError = 0 do
  begin
    Write(S.Name, ' ');
    FindNext(S)
  end;
  WriteLn
end.
`)
	var out bytes.Buffer
	_, err := runner.Run(context.Background(), res.Wasm, runner.Options{
		Stdout:   &out,
		Dirs:     map[string]string{"/": dir},
		Env:      []string{"KEYBOARD_IN=/tasten.keys"},
		Keyboard: &slowKeys{keys: []byte("ab")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := "xy tasten.keys \n"; out.String() != want {
		t.Errorf("Ausgabe = %q, want %q", out.String(), want)
	}
}
