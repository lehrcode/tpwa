package compiler

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/lehrcode/tpwa/compiler/internal/ast"
	"github.com/lehrcode/tpwa/compiler/internal/check"
	"github.com/lehrcode/tpwa/compiler/internal/ir"
	"github.com/lehrcode/tpwa/compiler/internal/lexer"
	"github.com/lehrcode/tpwa/compiler/internal/parser"
	"github.com/lehrcode/tpwa/compiler/internal/pe"
	"github.com/lehrcode/tpwa/compiler/internal/source"
	"github.com/lehrcode/tpwa/compiler/internal/types"
)

// walkIRExpr besucht alle Ausdrücke in einem IR-Ausdrucksbaum.
func walkIRExpr(e ir.Expr, fn func(ir.Expr)) {
	if e == nil {
		return
	}
	fn(e)
	switch e := e.(type) {
	case ir.Load:
		walkIRExpr(e.Addr, fn)
	case ir.Bin:
		walkIRExpr(e.X, fn)
		walkIRExpr(e.Y, fn)
	case ir.Un:
		walkIRExpr(e.X, fn)
	case ir.SetCmp:
		walkIRExpr(e.A, fn)
		walkIRExpr(e.B, fn)
	}
}

// walkIRFunc besucht alle Ausdrücke einer IR-Funktion.
func walkIRFunc(f *ir.Func, fn func(ir.Expr)) {
	for _, b := range f.Blocks {
		for _, in := range b.Instrs {
			switch in := in.(type) {
			case ir.Set:
				walkIRExpr(in.Val, fn)
			case ir.Store:
				walkIRExpr(in.Addr, fn)
				walkIRExpr(in.Val, fn)
			case ir.Copy:
				walkIRExpr(in.Dst, fn)
				walkIRExpr(in.Src, fn)
				walkIRExpr(in.N, fn)
			case ir.Fill:
				walkIRExpr(in.Dst, fn)
				walkIRExpr(in.Val, fn)
				walkIRExpr(in.N, fn)
			case ir.Call:
				for _, a := range in.Args {
					walkIRExpr(a, fn)
				}
			case ir.CallIndirect:
				walkIRExpr(in.Index, fn)
				for _, a := range in.Args {
					walkIRExpr(a, fn)
				}
			case ir.Grow:
				walkIRExpr(in.Pages, fn)
			}
		}
		if br, ok := b.Term.(ir.Branch); ok {
			walkIRExpr(br.Cond, fn)
		}
	}
}

// TestReadOnlyUnsigned prüft, dass readOnly in der IR vorzeichenlose
// Vergleiche (LtU/GeU) erzeugt, damit Adressen >= $80000000 keinen falschen
// Runtime error 216 auslösen.
func TestReadOnlyUnsigned(t *testing.T) {
	src := `program ReadOnlyTest;
var P: PChar;
begin
  P := 'abc';
  P^ := 'x';
  FillChar(P^, 1, 0)
end.
`
	for _, tc := range []struct {
		name     string
		defines  []string
		dataBase int64
		win32    bool
		wantGeU  bool
	}{
		{"wasip1", []string{"WASIP1", "CPU32"}, ir.DefaultDataBase, false, false},
		{"win32", []string{"WIN32", "CPU32", "CPUX86"}, pe.FirstSectionVA, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fsys := fstest.MapFS{"t.pas": {Data: []byte(src)}}
			lx, err := lexer.New(source.NewLoader(fsys, nil), "t.pas", source.NewDefines(tc.defines...))
			if err != nil {
				t.Fatal(err)
			}
			file, err := parser.Parse(lx)
			if err != nil {
				t.Fatal(err)
			}
			sys, err := parseSystem(tc.defines)
			if err != nil {
				t.Fatal(err)
			}
			info, err := check.Check(file, check.Config{System: sys, Layout: types.Layout32})
			if err != nil {
				t.Fatal(err)
			}
			m, err := ir.Lower(file.(*ast.Program), sys, info, ir.Options{
				StackSize: 1 << 20, DataBase: tc.dataBase, Win32: tc.win32, Layout: types.Layout32,
			})
			if err != nil {
				t.Fatal(err)
			}
			var gotLtU, gotGeU, gotSigned bool
			walkIRFunc(m.Main, func(e ir.Expr) {
				if b, ok := e.(ir.Bin); ok {
					switch b.Op {
					case ir.LtU:
						gotLtU = true
					case ir.GeU:
						gotGeU = true
					case ir.LtI, ir.GeI:
						gotSigned = true
					}
				}
			})
			if !gotLtU {
				t.Error("erwartet ir.LtU in readOnly")
			}
			if tc.wantGeU && !gotGeU {
				t.Error("erwartet ir.GeU in readOnly unter win32")
			}
			if gotSigned {
				t.Error("unerwarteter vorzeichenbehafteter Vergleich (LtI/GeI) in readOnly")
			}
		})
	}
}

// TestLayout64CheckAndIR prüft die 64-Bit-Vorbereitung im Typsystem, in der
// Typprüfung und im IR-Lowering (Layout64 samt rtl/system.pas mit CPU64).
func TestLayout64CheckAndIR(t *testing.T) {
	src := `program Test64;
type
  TRec = record
    Tag: Byte;
    Ptr: Pointer;
  end;
  TObj = object
    Tag: Byte;
    constructor Init;
    procedure Ping; virtual;
  end;
  PObj = ^TObj;

const
  PtrSize = SizeOf(Pointer);
  SizeIntSize = SizeOf(SizeInt);
  RecSize = SizeOf(TRec);
  ObjSize = SizeOf(TObj);

constructor TObj.Init;
begin
  Tag := 1
end;

procedure TObj.Ping;
begin
end;

var
  P: PObj;
  S: SizeInt;
  A, B: PChar;
begin
  New(P, Init);
  P^.Ping;
  Dispose(P);
  A := 'abc';
  B := A + 1;
  if SizeInt(A) < SizeInt(B) then
    S := Ofs(P);
  A^ := 'x';
  for S := 0 to 3 do
    case S of
      0..2: ;
    end
end.
`
	defines := []string{"WASIP1", "CPU64"}
	fsys := fstest.MapFS{"t64.pas": {Data: []byte(src)}}
	lx, err := lexer.New(source.NewLoader(fsys, nil), "t64.pas", source.NewDefines(defines...))
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.Parse(lx)
	if err != nil {
		t.Fatal(err)
	}
	sys, err := parseSystem(defines)
	if err != nil {
		t.Fatal(err)
	}
	info, err := check.Check(file, check.Config{System: sys, Layout: types.Layout64})
	if err != nil {
		t.Fatal(err)
	}

	constVal := func(name string) int64 {
		c, ok := info.Root.Syms[name].(*types.Const)
		if !ok {
			t.Fatalf("Konstante %s fehlt", name)
		}
		return c.Val.Int
	}
	if got := constVal("ptrsize"); got != 8 {
		t.Errorf("SizeOf(Pointer) = %d, want 8", got)
	}
	if got := constVal("sizeintsize"); got != 8 {
		t.Errorf("SizeOf(SizeInt) = %d, want 8", got)
	}
	if got := constVal("recsize"); got != 16 {
		t.Errorf("SizeOf(TRec) = %d, want 16 (1 Byte + 7 Padding + 8 Pointer)", got)
	}
	if got := constVal("objsize"); got != 16 {
		t.Errorf("SizeOf(TObj) = %d, want 16 (1 Byte + 7 Padding + 8 VMT-Zeiger)", got)
	}
	obj := info.Root.Syms["tobj"].(*types.TypeName).Type.(*types.Object)
	if obj.VMTOffset != 8 {
		t.Errorf("TObj.VMTOffset = %d, want 8", obj.VMTOffset)
	}

	m, err := ir.Lower(file.(*ast.Program), sys, info, ir.Options{StackSize: 1 << 20, Layout: types.Layout64})
	if err != nil {
		t.Fatal(err)
	}
	if m.PtrSize != 8 || m.AddrVT != ir.I64 || m.AddrMem != ir.MemI64 {
		t.Fatalf("Module-Layout falsch: PtrSize=%d AddrVT=%v AddrMem=%v", m.PtrSize, m.AddrVT, m.AddrMem)
	}
	var gotLtUL, gotLeUL, gotWideAddr bool
	walkIRFunc(m.Main, func(e ir.Expr) {
		switch e := e.(type) {
		case ir.Bin:
			if e.Op == ir.LtUL {
				gotLtUL = true
			}
			if e.Op == ir.LeUL {
				gotLeUL = true
			}
		case ir.Addr:
			if e.Wide && e.VT() == ir.I64 {
				gotWideAddr = true
			}
		}
	})
	if !gotLtUL {
		t.Error("erwartet ir.LtUL (64-Bit unsigned) in Main unter Layout64")
	}
	if !gotLeUL {
		t.Error("erwartet ir.LeUL (64-Bit unsigned for/case) in Main unter Layout64")
	}
	if !gotWideAddr {
		t.Error("erwartet ir.Addr{Wide: true} mit VT=I64 unter Layout64")
	}
}

// TestTargetDefines prüft, dass CPU32 unter beiden 32-Bit-Zielen gesetzt ist
// und CPUX86 ausschließlich beim Ziel win32.
func TestTargetDefines(t *testing.T) {
	src := `program DefTest;
begin
{$IFNDEF CPU32}
  FEHLER_CPU32_FEHLT;
{$ENDIF}
{$IFDEF WIN32}
  {$IFNDEF CPUX86}
  FEHLER_CPUX86_FEHLT;
  {$ENDIF}
{$ELSE}
  {$IFDEF CPUX86}
  FEHLER_CPUX86_UNERWARTET;
  {$ENDIF}
{$ENDIF}
end.
`
	fsys := fstest.MapFS{"def.pas": {Data: []byte(src)}}
	for _, target := range []Target{TargetWASIP1, TargetWin32} {
		if err := Check(context.Background(), "def.pas", Options{Target: target, FS: fsys}); err != nil {
			t.Errorf("Target %d: %v", target, err)
		}
	}
}
