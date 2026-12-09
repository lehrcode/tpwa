package compiler

import (
	"bytes"
	"context"
	"os"
	"testing"
	"testing/fstest"
)

// etappe30: Ressourcen in der .exe (PLAN.md, Etappe 30). Die Programme unter
// testdata/windows/ prüfen das Lesen der Ressourcen und die Fehler.

// Die Demos bringen Symbol und Manifest mit.
func TestDemoResources(t *testing.T) {
	manifest, err := os.ReadFile("../demos/tpwa.manifest")
	if err != nil {
		t.Fatal(err)
	}
	for _, demo := range []string{"fenster.pas", "notepad.pas"} {
		res, err := Compile(context.Background(), demo, Options{Target: TargetWin32, FS: os.DirFS("../demos")})
		if err != nil {
			t.Fatal(err)
		}
		f := parsePE(t, res.Exe)
		rsrc := f.Section(".rsrc")
		if rsrc == nil {
			t.Fatalf("%s: kein .rsrc", demo)
		}
		data, _ := rsrc.Data()
		if !bytes.Contains(data, manifest) || !bytes.Contains(data, []byte("M\x00A\x00I\x00N\x00I\x00C\x00O\x00N\x00")) {
			t.Errorf("%s: Manifest oder MAINICON fehlt", demo)
		}
	}
}

// Ohne Ressourcen bleibt die .exe ohne .rsrc; Ressourcen ändern nur den
// Abschnitt .rsrc, nicht den Code.
func TestResourcesOnlyInRsrc(t *testing.T) {
	manifest := `<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0"/>`
	build := func(src string) []byte {
		t.Helper()
		res, err := Compile(context.Background(), "p.pas", Options{Target: TargetWin32, FS: fstest.MapFS{
			"p.pas": {Data: []byte(src)}, "a.manifest": {Data: []byte(manifest)},
		}})
		if err != nil {
			t.Fatal(err)
		}
		return res.Exe
	}
	plain := parsePE(t, build("program P; begin WriteLn(1) end."))
	with := parsePE(t, build("program P; {$MANIFEST a} begin WriteLn(1) end."))
	if plain.Section(".rsrc") != nil || with.Section(".rsrc") == nil {
		t.Fatal(".rsrc falsch")
	}
	for _, name := range []string{".data", ".text", ".rdata", ".idata"} {
		a, _ := plain.Section(name).Data()
		b, _ := with.Section(name).Data()
		if !bytes.Equal(a, b) {
			t.Errorf("%s unterscheidet sich", name)
		}
	}
	// {$R *.res} sucht die .res neben der Quelldatei
	_, err := Compile(context.Background(), "sub/prog.pas", Options{Target: TargetWin32, FS: fstest.MapFS{
		"sub/prog.pas": {Data: []byte("program P; {$R *.res} begin end.")},
	}})
	wantDiag(t, err, 15)
	if d := err.(*Diagnostic); d.Msg != "File not found (prog.res)" {
		t.Errorf("Meldung %q", d.Msg)
	}
	// {$R *.res} in einer Include-Datei nimmt wie in Delphi den Namen von
	// Programm bzw. Unit, nicht den der Include-Datei.
	_, err = Compile(context.Background(), "sub/prog.pas", Options{Target: TargetWin32, FS: fstest.MapFS{
		"sub/prog.pas": {Data: []byte("program P; {$I ../inc/res.inc} begin end.")},
		"inc/res.inc":  {Data: []byte("{$R *.res}")},
	}})
	wantDiag(t, err, 15)
	if d := err.(*Diagnostic); d.File != "inc/res.inc" || d.Msg != "File not found (prog.res)" {
		t.Errorf("Meldung %s: %q", d.File, d.Msg)
	}
	_, err = Compile(context.Background(), "sub/prog.pas", Options{Target: TargetWin32, FS: fstest.MapFS{
		"sub/prog.pas":  {Data: []byte("program P; uses Hilfs; begin end.")},
		"sub/hilfs.pas": {Data: []byte("unit Hilfs; interface implementation {$I ../inc/res.inc} end.")},
		"inc/res.inc":   {Data: []byte("{$R *.res}")},
	}})
	wantDiag(t, err, 15)
	if d := err.(*Diagnostic); d.File != "inc/res.inc" || d.Msg != "File not found (hilfs.res)" {
		t.Errorf("Meldung %s: %q", d.File, d.Msg)
	}
	// Und mit vorhandener Datei neben dem Programm wird sie gefunden
	resInc, err := Compile(context.Background(), "sub/prog.pas", Options{Target: TargetWin32, FS: fstest.MapFS{
		"sub/prog.pas":      {Data: []byte("program P; {$I ../inc/res.inc} begin end.")},
		"inc/res.inc":       {Data: []byte("{$MANIFEST *}")},
		"sub/prog.manifest": {Data: []byte(manifest)},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if parsePE(t, resInc.Exe).Section(".rsrc") == nil {
		t.Error("Manifest über Include nicht eingebunden")
	}
	// Check meldet Fehler in Ressourcen wie Compile
	err = Check(context.Background(), "p.pas", Options{Target: TargetWin32, FS: fstest.MapFS{
		"p.pas": {Data: []byte("program P; {$ICON fehlt} begin end.")},
	}})
	wantDiag(t, err, 15)
}
