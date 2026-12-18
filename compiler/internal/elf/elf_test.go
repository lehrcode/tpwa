package elf

import (
	"bytes"
	stdelf "debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lehrcode/tpwa/compiler/internal/obj"
)

// mini baut ein Programm, das exit_group(7) aufruft und dabei die Adresse
// einer Variable in .data und einer Konstante in .rdata lädt.
func mini() *obj.File {
	data := &obj.Section{Name: ".data", Data: make([]byte, 8), BSS: 5000, Write: true}
	text := &obj.Section{Name: ".text", Exec: true, Data: []byte{
		0x48, 0x8D, 0x05, 0, 0, 0, 0, // lea rax, [rip+data]
		0xB8, 0, 0, 0, 0, // mov eax, rdata (absolut)
		0xBF, 7, 0, 0, 0, // mov edi, 7
		0xB8, 231, 0, 0, 0, // mov eax, 231
		0x0F, 0x05, // syscall
	}}
	rdata := &obj.Section{Name: ".rdata", Data: make([]byte, 8)}
	text.Relocs = []obj.Reloc{
		{Off: 3, Kind: obj.Rel32, Target: obj.Ref{Sec: data}},
		{Off: 8, Kind: obj.Abs32, Target: obj.Ref{Sec: rdata, Off: 4}},
	}
	data.Relocs = []obj.Reloc{{Off: 0, Kind: obj.Abs64, Target: obj.Ref{Sec: text, Off: 12}}}
	f := &obj.File{Sections: []*obj.Section{data, text, rdata}, Entry: obj.Ref{Sec: text}}
	f.Symbols = []obj.Symbol{{Name: "main", Sec: text, Off: 0, Size: int64(len(text.Data))}}
	return f
}

func TestWrite(t *testing.T) {
	b, err := Write(mini(), Options{Class64: true})
	if err != nil {
		t.Fatal(err)
	}
	f, err := stdelf.NewFile(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if f.Class != stdelf.ELFCLASS64 || f.Machine != stdelf.EM_X86_64 || f.Type != stdelf.ET_EXEC {
		t.Errorf("Kopf %v %v %v", f.Class, f.Machine, f.Type)
	}
	text := f.Section(".text")
	if text == nil || text.Addr != FirstSectionVA+2*PageSize || f.Entry != text.Addr {
		t.Fatalf(".text %+v, Einsprung %#x", text, f.Entry)
	}
	// Segmente: Köpfe, drei Abschnitte, PT_GNU_STACK ohne X
	var loads []*stdelf.Prog
	stack := false
	for _, p := range f.Progs {
		switch p.Type {
		case stdelf.PT_LOAD:
			loads = append(loads, p)
			if p.Off%PageSize != p.Vaddr%PageSize || p.Align != PageSize {
				t.Errorf("Segment %#x nicht ausgerichtet (Versatz %#x)", p.Vaddr, p.Off)
			}
		case stdelf.PT_GNU_STACK:
			stack = true
			if p.Flags&stdelf.PF_X != 0 {
				t.Error("PT_GNU_STACK ausführbar")
			}
		case stdelf.PT_INTERP, stdelf.PT_DYNAMIC:
			t.Errorf("Segment %v in einem statischen Programm", p.Type)
		}
	}
	if !stack || len(loads) != 4 {
		t.Fatalf("%d PT_LOAD, PT_GNU_STACK %v", len(loads), stack)
	}
	wantFlags := []stdelf.ProgFlag{stdelf.PF_R, stdelf.PF_R | stdelf.PF_W, stdelf.PF_R | stdelf.PF_X, stdelf.PF_R}
	for i, p := range loads {
		if p.Flags != wantFlags[i] {
			t.Errorf("PT_LOAD %d: Flags %v, want %v", i, p.Flags, wantFlags[i])
		}
	}
	if d := loads[1]; d.Filesz != 8 || d.Memsz != 5008 {
		t.Errorf("Daten: Datei %d, Speicher %d", d.Filesz, d.Memsz)
	}
	if bss := f.Section(".bss"); bss == nil || bss.Size != 5000 || bss.Type != stdelf.SHT_NOBITS {
		t.Errorf(".bss %+v", bss)
	}
	// Relocations
	code, _ := text.Data()
	le := func(b []byte) uint64 {
		var v uint64
		for i := len(b) - 1; i >= 0; i-- {
			v = v<<8 | uint64(b[i])
		}
		return v
	}
	if rel := int32(le(code[3:7])); text.Addr+7+uint64(rel) != FirstSectionVA {
		t.Errorf("Rel32 zeigt auf %#x", text.Addr+7+uint64(rel))
	}
	rod := f.Section(".rodata")
	if rod == nil || le(code[8:12]) != rod.Addr+4 {
		t.Errorf("Abs32 %#x, .rodata %+v", le(code[8:12]), rod)
	}
	d, _ := f.Section(".data").Data()
	if le(d[:8]) != text.Addr+12 {
		t.Errorf("Abs64 %#x", le(d[:8]))
	}
	syms, err := f.Symbols()
	if err != nil || len(syms) != 1 || syms[0].Name != "main" || syms[0].Value != text.Addr ||
		syms[0].Size != uint64(len(code)) || stdelf.ST_TYPE(syms[0].Info) != stdelf.STT_FUNC {
		t.Errorf("Symbole %+v (%v)", syms, err)
	}
}

// TestWrite32 prüft die Köpfe von ELF32 (i386).
func TestWrite32(t *testing.T) {
	f := mini()
	f.Sections[1].Relocs = f.Sections[1].Relocs[:1]
	f.Sections[0].Relocs = nil
	b, err := Write(f, Options{})
	if err != nil {
		t.Fatal(err)
	}
	e, err := stdelf.NewFile(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if e.Class != stdelf.ELFCLASS32 || e.Machine != stdelf.EM_386 || len(e.Progs) != 5 {
		t.Errorf("Kopf %v %v, %d Segmente", e.Class, e.Machine, len(e.Progs))
	}
	if syms, err := e.Symbols(); err != nil || len(syms) != 1 || syms[0].Name != "main" {
		t.Errorf("Symbole %+v (%v)", syms, err)
	}
}

// TestImportRefused: Importe gibt es unter Linux nicht.
func TestImportRefused(t *testing.T) {
	f := mini()
	im := f.Import("libc.so.6", "exit")
	f.Sections[1].Relocs = append(f.Sections[1].Relocs, obj.Reloc{Off: 13, Kind: obj.Abs32, Target: obj.Ref{Import: im}})
	if _, err := Write(f, Options{Class64: true}); err == nil {
		t.Error("Import ohne Fehler")
	}
}

// TestRun startet das Mini-Programm (nur unter linux/amd64) und prüft den
// Exit-Code; readelf und objdump müssen die Datei ohne Warnung lesen.
func TestRun(t *testing.T) {
	b, err := Write(mini(), Options{Class64: true})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "mini")
	if err := os.WriteFile(path, b, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tool := range [][]string{{"readelf", "-a", "-W"}, {"objdump", "-d"}} {
		if _, err := exec.LookPath(tool[0]); err != nil {
			continue
		}
		out, err := exec.Command(tool[0], append(tool[1:], path)...).CombinedOutput()
		if err != nil || strings.Contains(strings.ToLower(string(out)), "warning") {
			t.Errorf("%s: %v\n%s", tool[0], err, out)
		}
		if tool[0] == "objdump" && !strings.Contains(string(out), "<main>:") {
			t.Errorf("objdump kennt main nicht:\n%s", out)
		}
	}
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("nur unter linux/amd64 ausführbar")
	}
	err = exec.Command(path).Run()
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 7 {
		t.Errorf("Exit: %v", err)
	}
}
