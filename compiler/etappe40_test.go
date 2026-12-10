package compiler

import (
	"context"
	"fmt"
	"testing"
	"testing/fstest"
)

// etappe40: win64 – Registervariablen und weitere Geschwindigkeits-
// optimierungen (docs/etappen.md, Etappe 40).

// TestWin64HugeData prüft, dass ein Programm, dessen Daten über 2 GB
// reichen, unter win64 übersetzt wird: Globale Arrays bleiben dann
// RIP-relativ (lea), statt [Index*Größe+Adresse] mit einer absoluten
// 32-Bit-Adresse, die pe.Write über 2 GB ablehnen würde. Mit kleinen Arrays
// ist derselbe Code kürzer.
func TestWin64HugeData(t *testing.T) {
	const src = `program P;
var
  A: array[0..%d] of Int64;
  B: array[0..%d] of Int64;
  I, S: Integer;
begin
  for I := 0 to 99 do
    A[I] := I;
  S := 0;
  for I := 0 to 99 do
  begin
    B[I] := A[I] * 2;
    S := S + B[I] + A[99 - I]
  end;
  WriteLn(S)
end.
`
	text := func(n int) int {
		res, err := Compile(context.Background(), "p.pas", Options{
			Target: TargetWin64,
			FS:     fstest.MapFS{"p.pas": {Data: []byte(fmt.Sprintf(src, n, n))}},
			Limits: Limits{MaxStaticData: 4 << 30},
		})
		if err != nil {
			t.Fatalf("%d Elemente: %v", n, err)
		}
		return int(parsePE(t, res.Exe).Section(".text").VirtualSize)
	}
	small := text(99)
	huge := text(200_000_000) // je 1,6 GB, zusammen über 2 GB
	if small >= huge {
		t.Errorf(".text mit kleinen Arrays %d Byte, mit großen %d: erwartet kürzer", small, huge)
	}
}
