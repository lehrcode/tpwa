package compilereq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/lehrcode/tpwa/compiler"
)

const hallo = "program Hallo; begin WriteLn('Hallo') end."

func decodeHandle(t *testing.T, line string) Response {
	t.Helper()
	req, err := Decode([]byte(line))
	if err != nil {
		return RequestError(req.ID, err)
	}
	return Handle(context.Background(), req)
}

func TestSuccessByteEqual(t *testing.T) {
	for _, target := range []string{"", "wasip1", "wasi"} {
		line := fmt.Sprintf(`{"id": "a1", "files": {"hallo.pas": %q}, "target": %q}`, hallo, target)
		resp := decodeHandle(t, line)
		if resp.Kind != "" || resp.Error != "" {
			t.Fatalf("%s: %+v", target, resp)
		}
		res, err := compiler.Compile(context.Background(), "hallo.pas", compiler.Options{
			Target: compiler.TargetWASIP1, FS: fstest.MapFS{"hallo.pas": {Data: []byte(hallo)}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(resp.Wasm, res.Wasm) {
			t.Errorf("%s: Modul weicht von compiler.Compile ab", target)
		}
		if string(resp.ID) != `"a1"` {
			t.Errorf("id = %s", resp.ID)
		}
		// Das Modul steht base64-kodiert im JSON.
		out, _ := json.Marshal(resp)
		if !strings.Contains(string(out), `"wasm":"AGFzbQ`) {
			t.Errorf("JSON %.60s…", out)
		}
	}
}

func TestSourceError(t *testing.T) {
	resp := decodeHandle(t, `{"id": 7, "files": {"p.pas": "program P;\nbegin\n  x := 1\nend."}}`)
	want := Response{ID: json.RawMessage("7"), Kind: KindSource, Error: "p.pas(3,3): Error 3: Unknown identifier (x)",
		File: "p.pas", Line: 3, Column: 3, Code: 3}
	got, _ := json.Marshal(resp)
	exp, _ := json.Marshal(want)
	if string(got) != string(exp) {
		t.Errorf("\n got: %s\nwant: %s", got, exp)
	}
}

func TestBadRequests(t *testing.T) {
	tests := []struct{ name, line, want string }{
		{"kein json", `{"files": `, "JSON"},
		{"unbekanntes feld", `{"id": 1, "files": {"p.pas": "x"}, "limits": {"maxDeph": 3}}`, "maxDeph"},
		{"files fehlt", `{"id": 1}`, "files"},
		{"main fehlt", `{"files": {"a.pas": "x", "b.pas": "y"}}`, "main"},
		{"main unbekannt", `{"files": {"a.pas": "x"}, "main": "b.pas"}`, "b.pas"},
		{"name mit ..", `{"files": {"../x.pas": "x"}}`, "../x.pas"},
		{"name absolut", `{"files": {"/x.pas": "x"}}`, "/x.pas"},
		{"ziel", `{"files": {"p.pas": "x"}, "target": "dos"}`, "dos"},
		{"ziel gojs", `{"files": {"p.pas": "x"}, "target": "gojs"}`, "unbekanntes target"},
		{"stack negativ", `{"files": {"p.pas": "x"}, "stack": -1}`, "Stack"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := decodeHandle(t, tt.line)
			if resp.Kind != KindRequest || !strings.Contains(resp.Error, tt.want) {
				t.Errorf("%+v, want kind request mit %q", resp, tt.want)
			}
		})
	}
	// Auch bei einer kaputten Anfrage kommt die id zurück, soweit lesbar.
	if resp := decodeHandle(t, `{"id": 42, "files": {"p.pas": "x"}, "foo": 1}`); string(resp.ID) != "42" {
		t.Errorf("id = %s", resp.ID)
	}
}

func TestLimitsReachCompiler(t *testing.T) {
	resp := decodeHandle(t, `{"files": {"p.pas": "program P; var x: Integer; begin x := ((((1)))) end."}, "limits": {"maxDepth": 4}}`)
	if resp.Kind != KindSource || resp.Code != 904 {
		t.Errorf("%+v", resp)
	}
	resp = decodeHandle(t, `{"files": {"p.pas": "program P; var A: array[1..2000] of Byte; begin end."}, "limits": {"maxStaticData": 1000}}`)
	if resp.Code != 49 {
		t.Errorf("%+v", resp)
	}
}

func TestNoHostFiles(t *testing.T) {
	for _, inc := range []string{"/etc/passwd", "../geheim.inc", `..\geheim.inc`} {
		src, _ := json.Marshal(map[string]any{"files": map[string]string{"p.pas": "program P; {$I " + inc + "} begin end."}})
		resp := decodeHandle(t, string(src))
		if resp.Kind != KindSource || (resp.Code != 14 && resp.Code != 15) {
			t.Errorf("{$I %s}: %+v", inc, resp)
		}
	}
}

func TestTimeout(t *testing.T) {
	src := "program P; var x: Integer; begin\n" + strings.Repeat("x := 1;\n", 300_000) + "end."
	req := Request{Files: map[string]string{"p.pas": src}, Limits: Limits{MaxTokens: -1}}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if resp := Handle(ctx, req); resp.Kind != KindTimeout {
		t.Errorf("%+v", resp)
	}
}

func TestInternal(t *testing.T) {
	broken := func(context.Context, string, compiler.Options) (*compiler.Result, error) {
		return nil, fmt.Errorf("%w: kaputt", compiler.ErrInternal)
	}
	resp := handle(context.Background(), Request{Files: map[string]string{"p.pas": hallo}}, Settings{}, broken)
	if resp.Kind != KindInternal || !strings.Contains(resp.Error, "kaputt") {
		t.Errorf("%+v", resp)
	}
	panicky := func(context.Context, string, compiler.Options) (*compiler.Result, error) { panic("au") }
	resp = handle(context.Background(), Request{Files: map[string]string{"p.pas": hallo}}, Settings{}, panicky)
	if resp.Kind != KindInternal || !strings.Contains(resp.Error, "au") {
		t.Errorf("%+v", resp)
	}
}

// binaryFiles nimmt binäre Dateien auf, etwa ein Symbol für {$ICON}
// (Etappe 30).
func TestBinaryFiles(t *testing.T) {
	icon, err := os.ReadFile("../../testdata/etappe30/test.ico")
	if err != nil {
		t.Fatal(err)
	}
	src := "program P; {$ICON prog} begin end."
	line, _ := json.Marshal(map[string]any{"files": map[string]string{"p.pas": src},
		"binaryFiles": map[string][]byte{"prog.ico": icon}, "target": "win32"})
	resp := decodeHandle(t, string(line))
	if resp.Kind != "" || !bytes.HasPrefix(resp.Exe, []byte("MZ")) {
		t.Fatalf("%s %s", resp.Kind, resp.Error)
	}
	res, err := compiler.Compile(context.Background(), "p.pas", compiler.Options{Target: compiler.TargetWin32,
		FS: fstest.MapFS{"p.pas": {Data: []byte(src)}, "prog.ico": {Data: icon}}})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(resp.Exe, res.Exe) || !bytes.Contains(res.Exe, icon[len(icon)-64:]) {
		t.Error(".exe weicht ab oder enthält das Symbol nicht")
	}
	// ohne die Datei: Error 15
	resp = decodeHandle(t, fmt.Sprintf(`{"files": {"p.pas": %q}, "target": "win32"}`, src))
	if resp.Code != 15 {
		t.Errorf("ohne Symbol: %+v", resp)
	}
	// Name doppelt
	resp = decodeHandle(t, `{"files": {"p.pas": "x"}, "binaryFiles": {"p.pas": "AA=="}}`)
	if resp.Kind != KindRequest {
		t.Errorf("doppelter Name: %+v", resp)
	}
}

// "target": "win32" liefert die .exe in exe statt wasm (Etappe 23).
func TestWin32(t *testing.T) {
	line := fmt.Sprintf(`{"id": 1, "files": {"hallo.pas": %q}, "target": "win32"}`, hallo)
	resp := decodeHandle(t, line)
	if resp.Kind != "" || len(resp.Wasm) != 0 || !bytes.HasPrefix(resp.Exe, []byte("MZ")) {
		t.Fatalf("%+v", resp.Kind)
	}
	res, err := compiler.Compile(context.Background(), "hallo.pas", compiler.Options{
		Target: compiler.TargetWin32, FS: fstest.MapFS{"hallo.pas": {Data: []byte(hallo)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(resp.Exe, res.Exe) {
		t.Error(".exe weicht von compiler.Compile ab")
	}
	out, _ := json.Marshal(resp)
	if !strings.Contains(string(out), `"exe":"TV`) { // "MZ" base64-kodiert
		t.Errorf("JSON %.60s…", out)
	}
}

// "target": "win64" liefert die 64-Bit-.exe in exe statt wasm (Etappe 36).
func TestWin64(t *testing.T) {
	line := fmt.Sprintf(`{"id": 2, "files": {"hallo.pas": %q}, "target": "win64"}`, hallo)
	resp := decodeHandle(t, line)
	if resp.Kind != "" || len(resp.Wasm) != 0 || !bytes.HasPrefix(resp.Exe, []byte("MZ")) {
		t.Fatalf("%+v", resp)
	}
	res, err := compiler.Compile(context.Background(), "hallo.pas", compiler.Options{
		Target: compiler.TargetWin64, FS: fstest.MapFS{"hallo.pas": {Data: []byte(hallo)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(resp.Exe, res.Exe) {
		t.Error(".exe weicht von compiler.Compile ab")
	}
}

// "target": "linux64" bzw. "linux32" liefert das ELF in exe statt wasm
// (Etappen 55, 57).
func TestLinux(t *testing.T) {
	for name, target := range map[string]compiler.Target{"linux64": compiler.TargetLinux64, "linux32": compiler.TargetLinux32} {
		line := fmt.Sprintf(`{"id": 3, "files": {"hallo.pas": %q}, "target": %q}`, hallo, name)
		resp := decodeHandle(t, line)
		if resp.Kind != "" || len(resp.Wasm) != 0 || !bytes.HasPrefix(resp.Exe, []byte("\x7fELF")) {
			t.Fatalf("%s: %+v", name, resp)
		}
		res, err := compiler.Compile(context.Background(), "hallo.pas", compiler.Options{
			Target: target, FS: fstest.MapFS{"hallo.pas": {Data: []byte(hallo)}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(resp.Exe, res.Exe) {
			t.Errorf("%s: ELF weicht von compiler.Compile ab", name)
		}
	}
}

// TestRangeChecks prüft, dass Settings.RangeChecks beim Compiler ankommt
// (Etappe 41): dasselbe Modul wie {$R+} im Quelltext.
func TestRangeChecks(t *testing.T) {
	const prog = "program P; var A: array[1..2] of Byte; I: Integer; begin I := 3; A[I] := 1 end."
	files := func(src string) map[string]string { return map[string]string{"p.pas": src} }
	forced := HandleWith(context.Background(), Request{Files: files("{    }" + prog)}, Settings{RangeChecks: true})
	direct := Handle(context.Background(), Request{Files: files("{$R+}" + prog)})
	plain := Handle(context.Background(), Request{Files: files("{    }" + prog)})
	if forced.Kind != "" || direct.Kind != "" || plain.Kind != "" {
		t.Fatalf("Fehler: %q, %q, %q", forced.Error, direct.Error, plain.Error)
	}
	if !bytes.Equal(forced.Wasm, direct.Wasm) {
		t.Error("Settings.RangeChecks übersetzt anders als {$R+}")
	}
	if bytes.Equal(forced.Wasm, plain.Wasm) {
		t.Error("Settings.RangeChecks ohne Wirkung")
	}
}
