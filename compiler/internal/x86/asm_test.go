package x86

import (
	"encoding/hex"
	"testing"
)

// TestEncode prüft jeden benutzten Befehl gegen seine Kodierung aus dem
// Intel-Handbuch (beim Schreiben mit GNU as gegengeprüft; für [abs] und
// and eax, imm32 nimmt as die kürzere Akkumulator-Form, hier steht die
// gleichwertige ModRM-Form).
func TestEncode(t *testing.T) {
	cases := []struct {
		asm  string
		emit func(a *Asm)
		want string
	}{
		{"mov eax, 1", func(a *Asm) { a.MovRI(EAX, 1) }, "b801000000"},
		{"mov edi, -2", func(a *Asm) { a.MovRI(EDI, -2) }, "bffeffffff"},
		{"mov ebx, eax", func(a *Asm) { a.MovRR(EBX, EAX) }, "89c3"},
		{"mov eax, [ebp-4]", func(a *Asm) { a.Load(EAX, At(EBP, -4)) }, "8b45fc"},
		{"mov ecx, [ebp+8]", func(a *Asm) { a.Load(ECX, At(EBP, 8)) }, "8b4d08"},
		{"mov eax, [ebp-200]", func(a *Asm) { a.Load(EAX, At(EBP, -200)) }, "8b8538ffffff"},
		{"mov eax, [eax]", func(a *Asm) { a.Load(EAX, At(EAX, 0)) }, "8b00"},
		{"mov eax, [ebp+0]", func(a *Asm) { a.Load(EAX, At(EBP, 0)) }, "8b4500"},
		{"mov edx, [esp+4]", func(a *Asm) { a.Load(EDX, At(ESP, 4)) }, "8b542404"},
		{"mov eax, [esp]", func(a *Asm) { a.Load(EAX, At(ESP, 0)) }, "8b0424"},
		{"mov eax, [0x401000]", func(a *Asm) { a.Load(EAX, Abs(0x401000)) }, "8b0500104000"},
		{"mov [ebp-8], eax", func(a *Asm) { a.Store(At(EBP, -8), EAX) }, "8945f8"},
		{"mov [ecx+12], eax", func(a *Asm) { a.Store(At(ECX, 12), EAX) }, "89410c"},
		{"mov [ecx+2], ax", func(a *Asm) { a.Store16(At(ECX, 2), EAX) }, "66894102"},
		{"mov [ecx], al", func(a *Asm) { a.Store8(At(ECX, 0), EAX) }, "8801"},
		{"mov [ebp-1], dl", func(a *Asm) { a.Store8(At(EBP, -1), EDX) }, "8855ff"},
		{"mov dword ptr [ebp-4], 7", func(a *Asm) { a.StoreI(At(EBP, -4), 7) }, "c745fc07000000"},
		{"movzx eax, byte ptr [eax+3]", func(a *Asm) { a.Movzx8(EAX, At(EAX, 3)) }, "0fb64003"},
		{"movsx eax, byte ptr [ebp-1]", func(a *Asm) { a.Movsx8(EAX, At(EBP, -1)) }, "0fbe45ff"},
		{"movzx eax, word ptr [eax]", func(a *Asm) { a.Movzx16(EAX, At(EAX, 0)) }, "0fb700"},
		{"movsx ecx, word ptr [ebx+6]", func(a *Asm) { a.Movsx16(ECX, At(EBX, 6)) }, "0fbf4b06"},
		{"movzx eax, al", func(a *Asm) { a.MovzxRR8(EAX, EAX) }, "0fb6c0"},
		{"movsx eax, al", func(a *Asm) { a.MovsxRR8(EAX, EAX) }, "0fbec0"},
		{"movsx eax, ax", func(a *Asm) { a.MovsxRR16(EAX, EAX) }, "0fbfc0"},
		{"lea eax, [ebp-16]", func(a *Asm) { a.Lea(EAX, At(EBP, -16)) }, "8d45f0"},
		{"lea eax, [esp+8]", func(a *Asm) { a.Lea(EAX, At(ESP, 8)) }, "8d442408"},
		{"push eax", func(a *Asm) { a.PushR(EAX) }, "50"},
		{"push ebp", func(a *Asm) { a.PushR(EBP) }, "55"},
		{"pop ecx", func(a *Asm) { a.PopR(ECX) }, "59"},
		{"push 0", func(a *Asm) { a.PushI(0) }, "6a00"},
		{"push -11", func(a *Asm) { a.PushI(-11) }, "6af5"},
		{"push 1000", func(a *Asm) { a.PushI(1000) }, "68e8030000"},
		{"add eax, ecx", func(a *Asm) { a.AluRR(ADD, EAX, ECX) }, "01c8"},
		{"sub eax, ecx", func(a *Asm) { a.AluRR(SUB, EAX, ECX) }, "29c8"},
		{"and eax, ecx", func(a *Asm) { a.AluRR(AND, EAX, ECX) }, "21c8"},
		{"or eax, ecx", func(a *Asm) { a.AluRR(OR, EAX, ECX) }, "09c8"},
		{"xor eax, ecx", func(a *Asm) { a.AluRR(XOR, EAX, ECX) }, "31c8"},
		{"cmp eax, ecx", func(a *Asm) { a.AluRR(CMP, EAX, ECX) }, "39c8"},
		{"xor edx, edx", func(a *Asm) { a.AluRR(XOR, EDX, EDX) }, "31d2"},
		{"sub esp, 16", func(a *Asm) { a.AluRI(SUB, ESP, 16) }, "83ec10"},
		{"sub esp, 4096", func(a *Asm) { a.AluRI(SUB, ESP, 4096) }, "81ec00100000"},
		{"add eax, -1", func(a *Asm) { a.AluRI(ADD, EAX, -1) }, "83c0ff"},
		{"cmp eax, 0", func(a *Asm) { a.AluRI(CMP, EAX, 0) }, "83f800"},
		{"and eax, 255", func(a *Asm) { a.AluRI(AND, EAX, 255) }, "81e0ff000000"},
		{"imul eax, ecx", func(a *Asm) { a.Imul(EAX, ECX) }, "0fafc1"},
		{"cdq", func(a *Asm) { a.Cdq() }, "99"},
		{"idiv ecx", func(a *Asm) { a.Idiv(ECX) }, "f7f9"},
		{"neg eax", func(a *Asm) { a.Neg(EAX) }, "f7d8"},
		{"not eax", func(a *Asm) { a.Not(EAX) }, "f7d0"},
		{"shl eax, cl", func(a *Asm) { a.ShiftCL(SHL, EAX) }, "d3e0"},
		{"shr eax, cl", func(a *Asm) { a.ShiftCL(SHR, EAX) }, "d3e8"},
		{"sar eax, cl", func(a *Asm) { a.ShiftCL(SAR, EAX) }, "d3f8"},
		{"test eax, eax", func(a *Asm) { a.Test(EAX, EAX) }, "85c0"},
		{"sete al", func(a *Asm) { a.Setcc(CondE, EAX) }, "0f94c0"},
		{"setne al", func(a *Asm) { a.Setcc(CondNE, EAX) }, "0f95c0"},
		{"setl al", func(a *Asm) { a.Setcc(CondL, EAX) }, "0f9cc0"},
		{"setle al", func(a *Asm) { a.Setcc(CondLE, EAX) }, "0f9ec0"},
		{"setg al", func(a *Asm) { a.Setcc(CondG, EAX) }, "0f9fc0"},
		{"setge al", func(a *Asm) { a.Setcc(CondGE, EAX) }, "0f9dc0"},
		{"setb al", func(a *Asm) { a.Setcc(CondB, EAX) }, "0f92c0"},
		{"call eax", func(a *Asm) { a.CallR(EAX) }, "ffd0"},
		{"ret", func(a *Asm) { a.Ret(0) }, "c3"},
		{"ret 8", func(a *Asm) { a.Ret(8) }, "c20800"},
		{"rep movsb", func(a *Asm) { a.RepMovsb() }, "f3a4"},
		{"rep stosb", func(a *Asm) { a.RepStosb() }, "f3aa"},
		{"cld", func(a *Asm) { a.Cld() }, "fc"},
		{"std", func(a *Asm) { a.Std() }, "fd"},
		{"ud2", func(a *Asm) { a.Ud2() }, "0f0b"},
	}
	for _, c := range cases {
		var a Asm
		c.emit(&a)
		if got := hex.EncodeToString(a.B); got != c.want {
			t.Errorf("%s: %s, want %s", c.asm, got, c.want)
		}
	}
}

// Sprünge und Aufrufe auf Marken bekommen nach Finish den Abstand ab dem
// Ende des Befehls, auch rückwärts.
func TestLabels(t *testing.T) {
	var a Asm
	start := a.NewLabel()
	end := a.NewLabel()
	a.Bind(start)
	a.Jcc(CondE, end) // 0F 84 rel32 (6 Byte)
	a.Call(start)     // E8 rel32
	a.Jmp(start)      // E9 rel32
	a.Bind(end)
	a.Ret(0)
	if err := a.Finish(); err != nil {
		t.Fatal(err)
	}
	want := "0f840a000000" + "e8f5ffffff" + "e9f0ffffff" + "c3"
	if got := hex.EncodeToString(a.B); got != want {
		t.Errorf("%s, want %s", got, want)
	}
	var b Asm
	b.Jmp(b.NewLabel())
	if b.Finish() == nil {
		t.Error("offene Marke nicht gemeldet")
	}
}

// Verweise auf Importe und Daten werden als Relocations an der Stelle der
// vier Adressbytes vermerkt.
func TestRelocs(t *testing.T) {
	var a Asm
	a.CallSym("kernel32.dll!ExitProcess") // FF 15 [disp32]
	a.JmpSym("kernel32.dll!WriteFile")    // FF 25 [disp32]
	a.LoadSym(EAX, EAX, "", -4)           // 8B 04 85 [disp32]
	want := "ff1500000000" + "ff2500000000" + "8b0485fcffffff"
	if got := hex.EncodeToString(a.B); got != want {
		t.Errorf("%s, want %s", got, want)
	}
	wantRel := []Reloc{{2, Abs32, "kernel32.dll!ExitProcess"}, {8, Abs32, "kernel32.dll!WriteFile"}, {15, Abs32, ""}}
	if len(a.Relocs) != len(wantRel) {
		t.Fatalf("Relocs %v", a.Relocs)
	}
	for i, r := range wantRel {
		if a.Relocs[i] != r {
			t.Errorf("Reloc %d: %+v, want %+v", i, a.Relocs[i], r)
		}
	}
}
