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
		{"win32", []string{"MSWINDOWS", "WIN32", "CPU32", "CPUX86"}, pe.FirstSectionVA, true, true},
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
  CardSize = SizeOf(Cardinal);
  IntSize = SizeOf(Integer);
  LongSize = SizeOf(LongInt);
  Groesse = SizeOf(TRec);
  Hoch = High(Cardinal);
  Hex = $FFFFFFFF;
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
  S: Cardinal;
  I: Integer;
  L: LongInt;
  Code: Integer;
  R: Real;
  Txt: string;
  Dat: file;
  Puffer: array[1..16] of Byte;
  A, B: PChar;
begin
  New(P, Init);
  P^.Ping;
  Dispose(P);
  A := 'abc';
  B := A + 1;
  if Cardinal(A) < Cardinal(B) then
    S := Ofs(P);
  S := MemAvail;
  I := B - A;
  I := Trunc(2.5);
  S := Hex;
  Txt := 'abc';
  Txt := Copy(Txt, 2, 1) + Txt;
  I := Pos('b', Txt) + Length(Txt) + ParamCount + IOResult;
  Delete(Txt, 1, 1);
  Insert('x', Txt, 2);
  Str(I:5, Txt);
  Str(S, Txt);
  Val(Txt, I, Code);
  Val(Txt, S, Code);
  Val(Txt, L, Code);
  Val(Txt, R, Code);
  WriteLn(I, S, L, R:0:2, Txt, Txt[1], ParamStr(1), UpCase('a'));
  Read(I, S, L, R);
  ReadLn(Txt);
  Assign(Dat, 'x');
  Reset(Dat);
  Seek(Dat, I);
  I := FilePos(Dat) + FileSize(Dat);
  BlockRead(Dat, Puffer, 1, I);
  Close(Dat);
  GetMem(A, I);
  FreeMem(A, I);
  FillChar(Puffer, I, 0);
  Move(Puffer, Puffer, I);
  ChDir('x');
  GetDir(0, Txt);
  I := Random(I) + Trunc(R) + Round(R);
  R := Random + Sqrt(R) + Int(R) + Frac(R) + Sin(R) + Ln(R) + Exp(R);
  Halt(I);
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
	for name, want := range map[string]int64{"cardsize": 8, "intsize": 8, "longsize": 4, "hex": -1} {
		if got := constVal(name); got != want {
			t.Errorf("%s = %d, want %d", name, got, want)
		}
	}
	// Integer = Int64, Cardinal = QWord, SizeOf liefert Cardinal, P - Q
	// Integer, High(Cardinal) = High(QWord) (Etappe 35)
	for name, want := range map[string]types.Type{"groesse": types.QWord, "hoch": types.QWord, "maxint": types.Int64} {
		var c *types.Const
		if name == "maxint" {
			c = info.Universe.Syms[name].(*types.Const)
		} else {
			c = info.Root.Syms[name].(*types.Const)
		}
		if c.Type != want {
			t.Errorf("Typ von %s = %s, want %s", name, c.Type, want)
		}
	}
	var diff types.Type
	for e, tv := range info.Types {
		if b, ok := e.(*ast.BinaryExpr); ok && types.IsPChar(info.Types[b.X].Type) && types.IsPChar(info.Types[b.Y].Type) {
			diff = tv.Type
		}
	}
	if diff != types.Int64 {
		t.Errorf("Typ von B - A = %v, want Int64", diff)
	}
	if c := info.Root.Syms["hoch"].(*types.Const); c.Val.Int != -1 || !c.Val.U64 {
		t.Errorf("High(Cardinal) = %d (U64 %v), want Bitmuster -1 mit U64", c.Val.Int, c.Val.U64)
	}
	for name, want := range map[string]types.Type{"s": types.QWord, "i": types.Int64} {
		if v := info.Root.Syms[name].(*types.Var); v.Type != want {
			t.Errorf("Typ von %s = %s, want %s", name, v.Type, want)
		}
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
	for _, e := range irTypeErrors(m) {
		t.Error(e)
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
// und CPUX86 und MSWINDOWS (Etappe 35) ausschließlich beim Ziel win32.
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
  {$IFNDEF MSWINDOWS}
  FEHLER_MSWINDOWS_FEHLT;
  {$ENDIF}
{$ELSE}
  {$IFDEF MSWINDOWS}
  FEHLER_MSWINDOWS_UNERWARTET;
  {$ENDIF}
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
