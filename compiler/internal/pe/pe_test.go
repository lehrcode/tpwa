package pe

import (
	"bytes"
	stdpe "debug/pe"
	"encoding/binary"
	"slices"
	"strings"
	"testing"

	"github.com/lehrcode/tpwa/compiler/internal/obj"
)

// mini baut ein Programm, das ExitProcess(3) ruft: push 3; call [IAT].
func mini() *obj.File {
	f := &obj.File{}
	data := &obj.Section{Name: ".data", Data: []byte("abc"), BSS: 5000, Write: true}
	exit := f.Import("kernel32.dll", "ExitProcess")
	f.Import("kernel32.dll", "WriteFile")
	f.Import("user32.dll", "MessageBoxW")
	text := &obj.Section{Name: ".text", Exec: true, Data: []byte{0x6A, 0x03, 0xFF, 0x15, 0, 0, 0, 0}}
	text.Relocs = []obj.Reloc{{Off: 4, Kind: obj.Abs32, Target: obj.Ref{Import: exit}}}
	rdata := &obj.Section{Name: ".rdata", Data: make([]byte, 4)}
	rdata.Relocs = []obj.Reloc{{Off: 0, Kind: obj.Abs32, Target: obj.Ref{Sec: text, Off: 2}}}
	f.Sections = []*obj.Section{data, text, rdata}
	f.Entry = obj.Ref{Sec: text}
	return f
}

func TestWrite(t *testing.T) {
	for _, sub := range []uint16{0, SubsystemConsole, SubsystemGUI} {
		b, err := Write(mini(), Options{Subsystem: sub})
		if err != nil {
			t.Fatal(err)
		}
		p, err := stdpe.NewFile(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		if p.Machine != stdpe.IMAGE_FILE_MACHINE_I386 {
			t.Errorf("Machine %x", p.Machine)
		}
		if p.Characteristics&stdpe.IMAGE_FILE_LARGE_ADDRESS_AWARE == 0 {
			t.Error("LARGE_ADDRESS_AWARE nicht gesetzt")
		}
		oh := p.OptionalHeader.(*stdpe.OptionalHeader32)
		want := sub
		if want == 0 {
			want = SubsystemConsole
		}
		if oh.Subsystem != want || oh.ImageBase != ImageBase || oh.SizeOfStackReserve != 1<<20 {
			t.Errorf("Subsystem %d, ImageBase %x, Stack %d", oh.Subsystem, oh.ImageBase, oh.SizeOfStackReserve)
		}
		var names []string
		for _, s := range p.Sections {
			names = append(names, s.Name)
		}
		if !slices.Equal(names, []string{".data", ".text", ".rdata", ".idata"}) {
			t.Errorf("Abschnitte %v", names)
		}
		data := p.Section(".data")
		if data.VirtualAddress != FirstSectionVA-ImageBase || data.VirtualSize != 5003 {
			t.Errorf(".data bei %x mit %d Byte", data.VirtualAddress, data.VirtualSize)
		}
		text := p.Section(".text")
		if oh.AddressOfEntryPoint != text.VirtualAddress {
			t.Errorf("Einsprung %x, .text bei %x", oh.AddressOfEntryPoint, text.VirtualAddress)
		}
		syms, err := p.ImportedSymbols()
		if err != nil {
			t.Fatal(err)
		}
		slices.Sort(syms)
		if !slices.Equal(syms, []string{"ExitProcess:kernel32.dll", "MessageBoxW:user32.dll", "WriteFile:kernel32.dll"}) {
			t.Errorf("Importe %v", syms)
		}
		// Relocations: call [IAT] zeigt in .idata, die Tabelle in .rdata auf .text+2
		code, _ := text.Data()
		slot := binary.LittleEndian.Uint32(code[4:])
		idata := p.Section(".idata")
		if slot < ImageBase+idata.VirtualAddress || slot >= ImageBase+idata.VirtualAddress+idata.VirtualSize {
			t.Errorf("IAT-Eintrag %x außerhalb von .idata", slot)
		}
		rd, _ := p.Section(".rdata").Data()
		if got := binary.LittleEndian.Uint32(rd); got != ImageBase+text.VirtualAddress+2 {
			t.Errorf("Abs32 in .rdata %x", got)
		}
	}
}

// mini64 baut ein minimales 64-Bit-Programm mit .data, .text, .rdata, .pdata
// und Importen (inkl. einem Ordinal-Import) für PE32+.
func mini64() *obj.File {
	f := &obj.File{}
	data := &obj.Section{Name: ".data", Data: []byte("abcdef12"), BSS: 4096, Write: true}
	exit := f.Import("kernel32.dll", "ExitProcess")
	f.Import("kernel32.dll", "WriteFile")
	ord := &obj.Import{DLL: "user32.dll", Ordinal: 42}
	f.Imports = append(f.Imports, ord)

	// sub rsp, 40; mov ecx, 3; call [rip+ExitProcess]; ret (zwei Routinen für .pdata)
	code := []byte{
		0x48, 0x83, 0xEC, 0x28, // 0..4
		0xB9, 0x03, 0x00, 0x00, 0x00, // 4..9
		0xFF, 0x15, 0, 0, 0, 0, // 9..15 (Rel32 bei 11)
		0xC3, // 15..16 (Ende Funktion 1)
		0xC3, // 16..17 (Funktion 2)
	}
	text := &obj.Section{Name: ".text", Exec: true, Data: code}
	text.Relocs = []obj.Reloc{{Off: 11, Kind: obj.Rel32, Target: obj.Ref{Import: exit}}}

	// .rdata: 8-Byte Abs64-Zeiger auf .text+16, dahinter zwei 4-Byte UNWIND_INFO
	rdata := &obj.Section{Name: ".rdata", Data: make([]byte, 16)}
	rdata.Data[8] = 0x01  // Version 1, Flags 0
	rdata.Data[12] = 0x01 // Version 1, Flags 0
	rdata.Relocs = []obj.Reloc{{Off: 0, Kind: obj.Abs64, Target: obj.Ref{Sec: text, Off: 16}}}

	// .pdata: zwei lückenlose RUNTIME_FUNCTION-Einträge (0..16, 16..17)
	pdata := &obj.Section{Name: ".pdata", Data: make([]byte, 24)}
	pdata.Relocs = []obj.Reloc{
		{Off: 0, Kind: obj.RVA32, Target: obj.Ref{Sec: text, Off: 0}},
		{Off: 4, Kind: obj.RVA32, Target: obj.Ref{Sec: text, Off: 16}},
		{Off: 8, Kind: obj.RVA32, Target: obj.Ref{Sec: rdata, Off: 8}},
		{Off: 12, Kind: obj.RVA32, Target: obj.Ref{Sec: text, Off: 16}},
		{Off: 16, Kind: obj.RVA32, Target: obj.Ref{Sec: text, Off: 17}},
		{Off: 20, Kind: obj.RVA32, Target: obj.Ref{Sec: rdata, Off: 12}},
	}
	f.Sections = []*obj.Section{data, text, rdata, pdata}
	f.Entry = obj.Ref{Sec: text}
	return f
}

func TestWritePE64(t *testing.T) {
	b, err := Write(mini64(), Options{PE64: true, Subsystem: SubsystemGUI, StackReserve: 2 << 20})
	if err != nil {
		t.Fatal(err)
	}
	p, err := stdpe.NewFile(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if p.Machine != stdpe.IMAGE_FILE_MACHINE_AMD64 {
		t.Errorf("Machine %x, want %x", p.Machine, stdpe.IMAGE_FILE_MACHINE_AMD64)
	}
	if p.Characteristics&stdpe.IMAGE_FILE_LARGE_ADDRESS_AWARE == 0 {
		t.Error("LARGE_ADDRESS_AWARE nicht gesetzt")
	}
	if p.Characteristics&stdpe.IMAGE_FILE_32BIT_MACHINE != 0 {
		t.Error("32BIT_MACHINE darf bei PE32+ nicht gesetzt sein")
	}
	oh, ok := p.OptionalHeader.(*stdpe.OptionalHeader64)
	if !ok {
		t.Fatalf("OptionalHeader ist %T, want *OptionalHeader64", p.OptionalHeader)
	}
	if oh.Magic != 0x20B {
		t.Errorf("Magic %x, want 0x20b", oh.Magic)
	}
	if oh.ImageBase != ImageBase64 {
		t.Errorf("ImageBase %x, want %x", oh.ImageBase, ImageBase64)
	}
	if oh.MajorOperatingSystemVersion != 6 || oh.MinorOperatingSystemVersion != 1 ||
		oh.MajorSubsystemVersion != 6 || oh.MinorSubsystemVersion != 1 {
		t.Errorf("OS/Subsystem-Version %d.%d / %d.%d, want 6.1",
			oh.MajorOperatingSystemVersion, oh.MinorOperatingSystemVersion,
			oh.MajorSubsystemVersion, oh.MinorSubsystemVersion)
	}
	if oh.Subsystem != SubsystemGUI || oh.SizeOfStackReserve != 2<<20 {
		t.Errorf("Subsystem %d, Stack %d", oh.Subsystem, oh.SizeOfStackReserve)
	}
	if oh.DllCharacteristics&0x0040 != 0 {
		t.Error("DYNAMICBASE darf nicht gesetzt sein")
	}
	var names []string
	for _, s := range p.Sections {
		names = append(names, s.Name)
	}
	if !slices.Equal(names, []string{".data", ".text", ".rdata", ".pdata", ".idata"}) {
		t.Errorf("Abschnitte %v", names)
	}
	data := p.Section(".data")
	if int64(data.VirtualAddress) != FirstSectionVA64-ImageBase64 {
		t.Errorf(".data RVA %x", data.VirtualAddress)
	}
	text := p.Section(".text")
	rdata := p.Section(".rdata")
	pdata := p.Section(".pdata")
	idata := p.Section(".idata")

	// Exception-Verzeichnis zeigt auf .pdata
	ex := oh.DataDirectory[stdpe.IMAGE_DIRECTORY_ENTRY_EXCEPTION]
	if ex.VirtualAddress != pdata.VirtualAddress || ex.Size != 24 {
		t.Errorf("EXCEPTION-Verzeichnis %+v, want RVA %x Size 24", ex, pdata.VirtualAddress)
	}
	// .pdata sortiert und lückenlos
	pd, _ := pdata.Data()
	b0, e0, u0 := binary.LittleEndian.Uint32(pd[0:]), binary.LittleEndian.Uint32(pd[4:]), binary.LittleEndian.Uint32(pd[8:])
	b1, e1, u1 := binary.LittleEndian.Uint32(pd[12:]), binary.LittleEndian.Uint32(pd[16:]), binary.LittleEndian.Uint32(pd[20:])
	if b0 != text.VirtualAddress || e0 != text.VirtualAddress+16 || u0 != rdata.VirtualAddress+8 ||
		b1 != e0 || e1 != text.VirtualAddress+17 || u1 != rdata.VirtualAddress+12 {
		t.Errorf(".pdata = [%x..%x -> %x], [%x..%x -> %x]", b0, e0, u0, b1, e1, u1)
	}

	// Abs64 in .rdata zeigt auf ImageBase64 + text.RVA + 16
	rd, _ := rdata.Data()
	if got, want := binary.LittleEndian.Uint64(rd), uint64(ImageBase64)+uint64(text.VirtualAddress)+16; got != want {
		t.Errorf("Abs64 = %x, want %x", got, want)
	}
	// Rel32 in .text (call [rip+disp32]) zeigt auf ersten IAT-Eintrag (ExitProcess)
	tc, _ := text.Data()
	disp := int32(binary.LittleEndian.Uint32(tc[11:]))
	if got, want := int64(text.VirtualAddress)+15+int64(disp), int64(idata.VirtualAddress); got != want {
		t.Errorf("Rel32 Ziel RVA %x, want %x", got, want)
	}
	// 8-Byte-IAT + Ordinal-Bit 63 (user32.dll ist die 2. DLL hinter 3*8 = 24 Byte für kernel32)
	id, _ := idata.Data()
	if got := binary.LittleEndian.Uint64(id[24:]); got != (1<<63)|42 {
		t.Errorf("Ordinal-Eintrag = %x, want %x", got, uint64(1<<63)|42)
	}
	// Namen-Importe über debug/pe prüfen (debug/pe liest 64-Bit-ILT)
	syms, err := p.ImportedSymbols()
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(syms)
	if !slices.Equal(syms, []string{"ExitProcess:kernel32.dll", "WriteFile:kernel32.dll"}) {
		t.Errorf("ImportedSymbols %v", syms)
	}
}

func TestCheckPDataErrors(t *testing.T) {
	// nicht sortiert
	f := mini64()
	pdata := f.Sections[3]
	pdata.Relocs[0].Target.Off = 16
	pdata.Relocs[1].Target.Off = 17
	pdata.Relocs[3].Target.Off = 0
	pdata.Relocs[4].Target.Off = 16
	if _, err := Write(f, Options{PE64: true}); err == nil {
		t.Error("unsortiertes .pdata nicht abgelehnt")
	}
}

// TestWritePE64Abs32 prüft die Basis 0x400000 von PE32+ (Etappe 40) und
// absolute 32-Bit-Adressen im Code: Sie gehen nur, solange das Ziel unter
// 2 GB liegt (disp32/imm32 werden mit Vorzeichen erweitert).
func TestWritePE64Abs32(t *testing.T) {
	if ImageBase64 != 0x400000 {
		t.Fatalf("ImageBase64 = %#x, want 0x400000", ImageBase64)
	}
	f := mini64()
	data, text := f.Sections[0], f.Sections[1]
	// mov ecx, imm32 bekommt die Adresse von .data+4 (plus den alten Wert 3)
	text.Relocs = append(text.Relocs, obj.Reloc{Off: 5, Kind: obj.Abs32, Target: obj.Ref{Sec: data, Off: 4}})
	b, err := Write(f, Options{PE64: true})
	if err != nil {
		t.Fatal(err)
	}
	p, err := stdpe.NewFile(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	tc, _ := p.Section(".text").Data()
	if got, want := binary.LittleEndian.Uint32(tc[5:]), uint32(FirstSectionVA64+4+3); got != want {
		t.Errorf("Abs32 = %#x, want %#x", got, want)
	}

	// Ziel über 2 GB: abgelehnt
	f = mini64()
	data, text = f.Sections[0], f.Sections[1]
	data.BSS = 0x80000000
	text.Relocs = append(text.Relocs, obj.Reloc{Off: 5, Kind: obj.Abs32, Target: obj.Ref{Sec: data, Off: 0x7FFFF000}})
	if _, err := Write(f, Options{PE64: true}); err == nil || !strings.Contains(err.Error(), "über 2 GB") {
		t.Errorf("Abs32 über 2 GB: err = %v", err)
	}
}
