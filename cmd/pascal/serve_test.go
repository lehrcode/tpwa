package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

type serveResp struct {
	ID    json.RawMessage `json:"id"`
	Wasm  []byte          `json:"wasm"`
	Kind  string          `json:"kind"`
	Error string          `json:"error"`
	Code  int             `json:"code"`
}

func serveLines(t *testing.T, args []string, input string) ([]serveResp, int, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), append([]string{"serve"}, args...), strings.NewReader(input), &stdout, &stderr)
	var resps []serveResp
	sc := bufio.NewScanner(&stdout)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		var r serveResp
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatalf("keine JSON-Zeile: %q", sc.Text())
		}
		resps = append(resps, r)
	}
	return resps, code, stderr.String()
}

func req(id int, src string, extra string) string {
	s, _ := json.Marshal(src)
	return fmt.Sprintf(`{"id": %d, "files": {"p.pas": %s}%s}`, id, s, extra) + "\n"
}

const okProg = "program P; begin WriteLn('ok') end."

func TestServe(t *testing.T) {
	long := `{"id": 4, "files": {"p.pas": "` + strings.Repeat("x", 1<<20+10) + `"}}` + "\n"
	input := req(1, okProg, "") +
		req(2, "program P; begin x := 1 end.", "") +
		"kaputt\n" +
		"\n" + // Leerzeilen werden übersprungen
		long +
		req(5, okProg, `, "target": "wasip1"`) +
		req(6, okProg, `, "limits": {"maxDepht": 1}`) +
		req(7, okProg, "") +
		req(8, okProg, `, "target": "gojs"`)
	resps, code, stderr := serveLines(t, []string{"-maxrequest", "1"}, input)
	if code != 0 {
		t.Fatalf("Exit-Code %d, stderr %q", code, stderr)
	}
	want := []struct {
		id, kind string
		code     int
	}{
		{"1", "", 0}, {"2", "source", 3}, {"", "request", 0}, {"", "request", 0},
		{"5", "", 0}, {"6", "request", 0}, {"7", "", 0}, {"8", "request", 0},
	}
	if len(resps) != len(want) {
		t.Fatalf("%d Antworten, erwartet %d: %+v", len(resps), len(want), resps)
	}
	for i, w := range want {
		r := resps[i]
		if string(r.ID) != w.id || r.Kind != w.kind || r.Code != w.code {
			t.Errorf("Antwort %d: id=%s kind=%q code=%d error=%q", i+1, r.ID, r.Kind, r.Code, r.Error)
		}
		if w.kind == "" && !bytes.HasPrefix(r.Wasm, []byte("\x00asm")) {
			t.Errorf("Antwort %d: kein Modul", i+1)
		}
	}
	if !strings.Contains(resps[3].Error, "1 MB") {
		t.Errorf("zu lange Zeile: %q", resps[3].Error)
	}
}

func TestServeTimeout(t *testing.T) {
	// Die große Anfrage braucht über eine Sekunde, die kleine auch unter Last
	// nur einen Bruchteil von 300 ms.
	big := "program P; var x: Integer; begin\n" + strings.Repeat("x := 1;\n", 1_000_000) + "end."
	input := req(1, big, `, "limits": {"maxTokens": -1, "maxSourceBytes": -1}`) + req(2, okProg, "")
	resps, code, _ := serveLines(t, []string{"-timeout", "300ms"}, input)
	if code != 0 || len(resps) != 2 {
		t.Fatalf("Exit-Code %d, %d Antworten", code, len(resps))
	}
	if resps[0].Kind != "timeout" || resps[1].Kind != "" {
		t.Errorf("%+v", resps)
	}
}

func TestServeFlags(t *testing.T) {
	if _, code, _ := serveLines(t, []string{"-gibtsnicht"}, ""); code != 2 {
		t.Errorf("unbekannte Option: Exit-Code %d", code)
	}
	if _, code, _ := serveLines(t, []string{"datei.pas"}, ""); code != 2 {
		t.Errorf("Argument: Exit-Code %d", code)
	}
	if resps, code, _ := serveLines(t, nil, ""); code != 0 || len(resps) != 0 {
		t.Errorf("leere Eingabe: Exit-Code %d, %d Antworten", code, len(resps))
	}
}

// TestServeRangeChecks prüft die Startoption -rangechecks (Etappe 41): Sie
// gilt für jede Anfrage wie {$R+}, ein {$R-} in der Anfrage ist Error 917.
func TestServeRangeChecks(t *testing.T) {
	const prog = "program P; var A: array[1..2] of Byte; I: Integer; begin I := 3; A[I] := 1 end."
	input := req(1, prog, "") + req(2, "{$R+}"+prog, "") + req(3, "{$R-}"+prog, "")
	plain, code, stderr := serveLines(t, nil, input)
	if code != 0 || len(plain) != 3 {
		t.Fatalf("ohne Option: Exit-Code %d, %d Antworten, %s", code, len(plain), stderr)
	}
	forced, code, stderr := serveLines(t, []string{"-rangechecks"}, input)
	if code != 0 || len(forced) != 3 {
		t.Fatalf("-rangechecks: Exit-Code %d, %d Antworten, %s", code, len(forced), stderr)
	}
	if bytes.Equal(plain[0].Wasm, forced[0].Wasm) {
		t.Error("-rangechecks ohne Wirkung")
	}
	if len(forced[1].Wasm) != len(plain[1].Wasm) || forced[1].Kind != "" {
		t.Errorf("{$R+} mit -rangechecks: %d Byte, ohne %d (%s)", len(forced[1].Wasm), len(plain[1].Wasm), forced[1].Error)
	}
	if plain[2].Kind != "" {
		t.Errorf("{$R-} ohne Option: %s", plain[2].Error)
	}
	if forced[2].Kind != "source" || forced[2].Code != 917 ||
		!strings.Contains(forced[2].Error, "{$R-} contradicts -rangechecks") {
		t.Errorf("{$R-} mit -rangechecks: %+v", forced[2])
	}
}
