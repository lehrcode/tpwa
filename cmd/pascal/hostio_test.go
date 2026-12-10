package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const keysProg = `program Tasten;
uses Crt;
var
  S: string;
  W: WideChar;
begin
  Write('Wahl? ');
  WriteLn(ReadKey);
  ReadLn(S);
  WriteLn('Zeile: ', S);
  WriteLn('KeyPressed: ', KeyPressed);
  W := ReadKey;
  WriteLn(Ord(W), ' ', Ord(ReadKey), ' ', Ord(ReadKey));
  WriteLn('Ende: ', KeyPressed, ' ', Ord(ReadKey))
end.
`

const keysWant = "Wahl? 1\nZeile: Hammer\nKeyPressed: TRUE\n246 98 10\nEnde: TRUE 26\n"

// TestRunKeyboardStream prüft pascal run ohne Terminal: Tastatur und stdin
// lesen denselben Strom (Etappe 44), aus einem Reader und aus einer Pipe.
func TestRunKeyboardStream(t *testing.T) {
	dir := t.TempDir()
	prog := filepath.Join(dir, "tasten.pas")
	if err := os.WriteFile(prog, []byte(keysProg), 0o644); err != nil {
		t.Fatal(err)
	}
	const input = "1Hammer\n\xc3\xb6b\n"

	t.Run("Reader", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), []string{"run", prog}, strings.NewReader(input), &stdout, &stderr)
		if code != 0 || stdout.String() != keysWant {
			t.Errorf("Exit-Code %d, Ausgabe %q, stderr %q; want %q", code, stdout.String(), stderr.String(), keysWant)
		}
	})

	t.Run("Pipe", func(t *testing.T) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		go func() {
			io.WriteString(w, input)
			w.Close()
		}()
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), []string{"run", prog}, r, &stdout, &stderr)
		if code != 0 || stdout.String() != keysWant {
			t.Errorf("Exit-Code %d, Ausgabe %q, stderr %q; want %q", code, stdout.String(), stderr.String(), keysWant)
		}
	})
}

// fakeTerm ist ein Terminal aus einem festen Text; bereit, solange noch
// Bytes da sind.
type fakeTerm struct {
	data []byte
	raw  bool
}

func (f *fakeTerm) Raw() error           { f.raw = true; return nil }
func (f *fakeTerm) Restore()             { f.raw = false }
func (f *fakeTerm) Ready() bool          { return len(f.data) > 0 }
func (f *fakeTerm) Key() ([]byte, error) { return byteKey(f, f.Ready) }

func (f *fakeTerm) Read(p []byte) (int, error) {
	if len(f.data) == 0 {
		return 0, io.EOF
	}
	n := copy(p, f.data)
	f.data = f.data[n:]
	return n, nil
}

// TestTerminalKeys prüft die Tastatur am Terminal: Escape-Sequenzen fallen
// weg, ein ESC allein bleibt, und was nach einer Taste getippt ist, geht an
// das folgende Lesen von stdin (im Zeilenmodus).
func TestTerminalKeys(t *testing.T) {
	ft := &fakeTerm{data: []byte("a\x1b[A\x1b[1;5C\x1bOP\x1bxb\xc3\xa4\x1b")}
	h := &hostIO{term: ft}
	var got []byte
	for range 5 {
		var b [1]byte
		if _, err := h.Read(b[:]); err != nil {
			t.Fatal(err)
		}
		got = append(got, b[0])
		if !ft.raw {
			t.Fatal("Tastatur nicht im Raw-Mode")
		}
	}
	if want := "ab\xc3\xa4\x1b"; string(got) != want {
		t.Errorf("Tasten %q, want %q", got, want)
	}

	ft.data = []byte("xHallo\n")
	var b [1]byte
	if _, err := h.Read(b[:]); err != nil || b[0] != 'x' {
		t.Fatalf("Taste %q, %v", b[0], err)
	}
	line, err := io.ReadAll(h.stdin())
	if err != nil || string(line) != "Hallo\n" || ft.raw {
		t.Errorf("stdin %q, %v, Raw-Mode %v", line, err, ft.raw)
	}
}
