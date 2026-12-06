package pe

import (
	"bytes"
	stdpe "debug/pe"
	"encoding/binary"
	"slices"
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
