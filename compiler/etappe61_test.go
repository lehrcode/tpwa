package compiler

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
)

// etappe61: Unit CommDlg (PLAN.md, Etappe 61). Größen der Records und die
// Dialoge prüfen testdata/windows/commdlg_groessen.pas und
// commdlg_dialoge.pas auf beiden Windows-Zielen.

// Notepad deklariert keine external-Routinen mehr und holt die
// Standarddialoge aus der Unit CommDlg, auf beiden Windows-Zielen.
func TestNotepadCommDlg(t *testing.T) {
	text, err := os.ReadFile("../demos/notepad.pas")
	if err != nil {
		t.Fatal(err)
	}
	if regexp.MustCompile(`(?i)\bexternal\b`).Match(text) {
		t.Error("demos/notepad.pas enthält external")
	}
	want := []string{"GetOpenFileNameW", "GetSaveFileNameW", "ChooseFontW", "FindTextW", "ReplaceTextW", "IsDialogMessageW",
		"RegisterWindowMessageW"}
	for _, target := range []Target{TargetWin32, TargetWin64} {
		res, err := Compile(context.Background(), "notepad.pas", Options{Target: target, FS: os.DirFS("../demos")})
		if err != nil {
			t.Fatalf("%v: %v", target, err)
		}
		syms, err := parsePE(t, res.Exe).ImportedSymbols()
		if err != nil {
			t.Fatal(err)
		}
		all := strings.Join(syms, " ")
		for _, w := range want {
			if !strings.Contains(all, w) {
				t.Errorf("%v: Import %s fehlt (%s)", target, w, all)
			}
		}
	}
}

// Ohne Windows gibt es die Unit CommDlg nicht (Error 15 wie jede fehlende
// Unit).
func TestCommDlgOnlyWindows(t *testing.T) {
	for _, target := range []Target{TargetWASIP1, TargetLinux64, TargetLinux32} {
		_, err := Compile(context.Background(), "p.pas", Options{Target: target, FS: src("program P;\nuses CommDlg;\nbegin end.")})
		var d *Diagnostic
		if !errors.As(err, &d) || d.Code != 15 || !strings.Contains(d.Msg, "CommDlg.pas") {
			t.Errorf("%v: err = %v, want Error 15 mit CommDlg.pas", target, err)
		}
	}
}
