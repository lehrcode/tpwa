package runner_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing/fstest"

	"github.com/lehrcode/tpwa/compiler"
	"github.com/lehrcode/tpwa/runner"
)

// Übersetzt die Fakultät mit compiler.Compile und führt sie mit runner.Run aus.
func ExampleRun() {
	src := fstest.MapFS{"fak.pas": {Data: []byte(`program Fak;
var
  i: Integer;

function Fakultaet(n: Integer): LongInt;
begin
  if n <= 1 then Fakultaet := 1 else Fakultaet := n * Fakultaet(n - 1)
end;

begin
  for i := 1 to 5 do
    WriteLn(i, '! = ', Fakultaet(i));
  Halt(2)
end.
`)}}
	res, err := compiler.Compile(context.Background(), "fak.pas", compiler.Options{FS: src})
	if err != nil {
		fmt.Println(err)
		return
	}
	code, err := runner.Run(context.Background(), res.Wasm, runner.Options{
		Args:   []string{"fak"},
		Stdout: os.Stdout,
	})
	var rte *runner.RuntimeError
	if errors.As(err, &rte) {
		fmt.Println(rte)
		return
	}
	fmt.Println("Exit-Code:", code)
	// Output:
	// 1! = 1
	// 2! = 2
	// 3! = 6
	// 4! = 24
	// 5! = 120
	// Exit-Code: 2
}

func ExampleRuntimeError() {
	err := &runner.RuntimeError{Code: 200, File: "zahlen.pas", Line: 42, Proc: "Auswerten"}
	fmt.Println(err)
	// Output: Runtime error 200 at zahlen.pas(42) in Auswerten
}

// Die Umgebung des Programms; die Unit Dos liest sie mit GetEnv und nimmt
// die Ortszeit aus UTC_OFFSET_MIN.
func ExampleRun_env() {
	src := fstest.MapFS{"gruss.pas": {Data: []byte(`program Gruss;
uses Dos;
begin
  WriteLn('Hallo, ', GetEnv('NAME'), ' (', EnvCount, ' Variablen)')
end.
`)}}
	res, err := compiler.Compile(context.Background(), "gruss.pas", compiler.Options{FS: src})
	if err != nil {
		fmt.Println(err)
		return
	}
	if _, err := runner.Run(context.Background(), res.Wasm, runner.Options{
		Stdout: os.Stdout,
		Env:    []string{"NAME=Ada", "UTC_OFFSET_MIN=60"},
	}); err != nil {
		fmt.Println(err)
	}
	// Output: Hallo, Ada (2 Variablen)
}

// Ein Programm ruft Go-Funktionen als external-Routinen auf: Werte direkt,
// Strings über die Adresse und Memory.
func ExampleRun_imports() {
	src := fstest.MapFS{"gruss.pas": {Data: []byte(`program Gruss;
function Quadrat(X: Int64): Int64; external 'host' name 'square';
procedure Log(const S: string); external 'host' name 'log';
begin
  WriteLn(Quadrat(3000000000));
  Log('Hallo vom Programm')
end.
`)}}
	res, err := compiler.Compile(context.Background(), "gruss.pas", compiler.Options{FS: src})
	if err != nil {
		fmt.Println(err)
		return
	}
	_, err = runner.Run(context.Background(), res.Wasm, runner.Options{
		Stdout: os.Stdout,
		Imports: map[string]map[string]any{"host": {
			"square": func(x int64) int64 { return x * x },
			"log": func(m runner.Memory, addr uint32) {
				s, _ := m.ReadShortString(addr)
				fmt.Println("log:", s)
			},
		}},
	})
	if err != nil {
		fmt.Println(err)
	}
	// Output:
	// 9000000000000000000
	// log: Hallo vom Programm
}

// Übersetzt eine Bibliothek (library …; exports …;) und ruft ihre Exporte über
// runner.Load und Library.Call auf.
func ExampleLoad() {
	src := fstest.MapFS{"mathe.pas": {Data: []byte(`library Mathe;

function Quadrat(X: LongInt): LongInt;
begin
  Quadrat := X * X
end;

function Halb(X: Real): Real;
begin
  Halb := X / 2.0
end;

exports
  Quadrat name 'square',
  Halb;

begin
  WriteLn('Mathe bereit')
end.
`)}}
	res, err := compiler.Compile(context.Background(), "mathe.pas", compiler.Options{FS: src})
	if err != nil {
		fmt.Println(err)
		return
	}
	lib, err := runner.Load(context.Background(), res.Wasm, runner.Options{Stdout: os.Stdout})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer lib.Close(context.Background())

	fmt.Println("Exporte:", lib.Exports())
	r, err := lib.Call(context.Background(), "square", runner.EncodeI32(7))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("7^2 =", runner.DecodeI32(r[0]))

	r, err = lib.Call(context.Background(), "Halb", runner.EncodeF64(5.5))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("5.5/2 =", runner.DecodeF64(r[0]))
	// Output:
	// Mathe bereit
	// Exporte: [Halb square]
	// 7^2 = 49
	// 5.5/2 = 2.75
}

func ExampleExitError() {
	err := &runner.ExitError{Code: 7}
	fmt.Println(err)
	// Output: runner: Bibliothek beendet (Exit-Code 7)
}

func ExampleEncodeF64() {
	w := runner.EncodeF64(3.5)
	fmt.Println(runner.DecodeF64(w))
	fmt.Println(runner.DecodeI32(runner.EncodeI32(-5)))
	fmt.Println(runner.DecodeU32(runner.EncodeU32(3000000000)))
	fmt.Println(runner.DecodeI64(runner.EncodeI64(1000000000000)))
	fmt.Println(runner.DecodeF32(runner.EncodeF32(1.5)))
	// Output:
	// 3.5
	// -5
	// 3000000000
	// 1000000000000
	// 1.5
}

// Liefert ReadKey die Tasten aus einem festen Text: jede Taste ein Byte bzw.
// ein UTF-8-Zeichen, am Ende #26.
func ExampleKeyboard() {
	src := fstest.MapFS{"taste.pas": {Data: []byte(`program Taste;
uses Crt;
var
  W: WideChar;
begin
  Write('Weiter? ');
  if UpCase(ReadKey) = 'J' then
    WriteLn('ja');
  W := ReadKey;
  WriteLn(Ord(W), ' ', Ord(ReadKey))
end.
`)}}
	res, err := compiler.Compile(context.Background(), "taste.pas", compiler.Options{FS: src})
	if err != nil {
		fmt.Println(err)
		return
	}
	_, err = runner.Run(context.Background(), res.Wasm, runner.Options{
		Stdout:   os.Stdout,
		Keyboard: fixedKeys{strings.NewReader("jü")},
	})
	if err != nil {
		fmt.Println(err)
	}
	// Output:
	// Weiter? ja
	// 252 26
}

// fixedKeys ist eine Tastatur, auf der alle Tasten schon gedrückt sind.
type fixedKeys struct{ io.Reader }

func (fixedKeys) Ready() bool { return true }
