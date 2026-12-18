package x86

import (
	"encoding/hex"
	"testing"

	"github.com/lehrcode/tpwa/compiler/internal/ir"
)

// TestSyscall prüft den Systemaufruf unter linux32 (Etappe 57): Nummer und
// Argumente zuerst auf den Stapel, ebx, esi, edi und ebp sichern, alle
// Register vom Stapel laden (ebp zuletzt), int 0x80, Register
// wiederherstellen, Argumente abräumen. ecx und edx gehören dem
// Wertestapel und werden nicht gesichert.
func TestSyscall(t *testing.T) {
	cases := []struct {
		name string
		args int
		want string
	}{
		{"sechs", 6, "6a3c6a326a286a1e6a146a0a6a01" + "53565755" +
			"8b442410" + "8b5c2414" + "8b4c2418" + "8b54241c" + "8b742420" + "8b7c2424" + "8b6c2428" +
			"cd80" + "5d5f5e5b" + "83c41c"},
		{"zwei", 2, "6a146a0a6a01" + "53" + "8b442404" + "8b5c2408" + "8b4c240c" + "cd80" + "5b" + "83c40c"},
		{"keins", 0, "6a01" + "8b0424" + "cd80" + "83c404"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := &gen{m: &ir.Module{}, opts: Options{OS: Linux}, fn: &ir.Func{}, fr: &frame{}, avail: maskAll,
				slots: map[int32][]int32{}, pending: map[*ir.Var]*val{}}
			in := ir.Syscall{Nr: ir.IntConst{V: 1}}
			for i := 1; i <= c.args; i++ {
				in.Args = append(in.Args, ir.IntConst{V: int32(10 * i)})
			}
			g.syscall(in)
			if got := hex.EncodeToString(g.a.B); got != c.want {
				t.Errorf("Code\n got %s\nwant %s", got, c.want)
			}
		})
	}
}

// TestInt80 prüft die Kodierung von int 0x80.
func TestInt80(t *testing.T) {
	var a Asm
	a.Int80()
	if got := hex.EncodeToString(a.B); got != "cd80" {
		t.Errorf("int 0x80 = %s", got)
	}
}
