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
		// Etappe 24: Int64, SSE2, x87
		{"adc edx, ecx", func(a *Asm) { a.AluRR(ADC, EDX, ECX) }, "11ca"},
		{"sbb edx, ecx", func(a *Asm) { a.AluRR(SBB, EDX, ECX) }, "19ca"},
		{"adc edx, 0", func(a *Asm) { a.AluRI(ADC, EDX, 0) }, "83d200"},
		{"add eax, [ebp-8]", func(a *Asm) { a.AluRM(ADD, EAX, At(EBP, -8)) }, "0345f8"},
		{"sbb edx, [ebp-4]", func(a *Asm) { a.AluRM(SBB, EDX, At(EBP, -4)) }, "1b55fc"},
		{"cmp ecx, [esp+4]", func(a *Asm) { a.AluRM(CMP, ECX, At(ESP, 4)) }, "3b4c2404"},
		{"imul eax, [ebp+8]", func(a *Asm) { a.ImulRM(EAX, At(EBP, 8)) }, "0faf4508"},
		{"imul eax, ecx, 10", func(a *Asm) { a.ImulRRI(EAX, ECX, 10) }, "6bc10a"},
		{"imul ebx, ebx, 1000", func(a *Asm) { a.ImulRRI(EBX, EBX, 1000) }, "69dbe8030000"},
		{"mul dword ptr [esp+12]", func(a *Asm) { a.MulM(At(ESP, 12)) }, "f764240c"},
		{"div ecx", func(a *Asm) { a.Div(ECX) }, "f7f1"},
		{"idiv dword ptr [ebp-4]", func(a *Asm) { a.IdivM(At(EBP, -4)) }, "f77dfc"},
		{"shl eax, 1", func(a *Asm) { a.ShiftRI(SHL, EAX, 1) }, "d1e0"},
		{"sar edx, 31", func(a *Asm) { a.ShiftRI(SAR, EDX, 31) }, "c1fa1f"},
		{"rcl esi, 1", func(a *Asm) { a.ShiftRI(RCL, ESI, 1) }, "d1d6"},
		{"shld edx, eax, cl", func(a *Asm) { a.Shld(EDX, EAX) }, "0fa5c2"},
		{"shrd eax, edx, cl", func(a *Asm) { a.Shrd(EAX, EDX) }, "0fadd0"},
		{"shld edx, eax, 4", func(a *Asm) { a.ShldI(EDX, EAX, 4) }, "0fa4c204"},
		{"shrd eax, edx, 4", func(a *Asm) { a.ShrdI(EAX, EDX, 4) }, "0facd004"},
		{"test ecx, 32", func(a *Asm) { a.TestRI(ECX, 32) }, "f7c120000000"},
		{"test [eax], eax", func(a *Asm) { a.TestMR(At(EAX, 0), EAX) }, "8500"},
		{"push dword ptr [ebp-12]", func(a *Asm) { a.PushM(At(EBP, -12)) }, "ff75f4"},
		{"push dword ptr [0x401000]", func(a *Asm) { a.PushM(Abs(0x401000)) }, "ff3500104000"},
		{"call dword ptr [ebp+8]", func(a *Asm) { a.CallM(At(EBP, 8)) }, "ff5508"},
		{"jmp edx", func(a *Asm) { a.JmpR(EDX) }, "ffe2"},
		{"nop dword ptr [eax+eax*1+0] (disp8 0, Intel-Empfehlung)", func(a *Asm) { a.Nop5() }, "0f1f440000"},
		{"movsd xmm0, xmm1", func(a *Asm) { a.SseRR(MOVSD, 0, 1) }, "f20f10c1"},
		{"movsd xmm1, qword ptr [ebp-8]", func(a *Asm) { a.SseRM(MOVSD, 1, At(EBP, -8)) }, "f20f104df8"},
		{"movsd qword ptr [esp], xmm0", func(a *Asm) { a.SseRM(MOVSDst, 0, At(ESP, 0)) }, "f20f110424"},
		{"movss xmm2, dword ptr [eax+4]", func(a *Asm) { a.SseRM(MOVSS, 2, At(EAX, 4)) }, "f30f105004"},
		{"movss dword ptr [ecx], xmm3", func(a *Asm) { a.SseRM(MOVSSst, 3, At(ECX, 0)) }, "f30f1119"},
		{"sqrtsd xmm0, xmm0", func(a *Asm) { a.SseRR(SQRTSD, 0, 0) }, "f20f51c0"},
		{"addsd xmm0, xmm1", func(a *Asm) { a.SseRR(ADDSD, 0, 1) }, "f20f58c1"},
		{"mulsd xmm2, qword ptr [ebp-16]", func(a *Asm) { a.SseRM(MULSD, 2, At(EBP, -16)) }, "f20f5955f0"},
		{"subsd xmm7, xmm6", func(a *Asm) { a.SseRR(SUBSD, 7, 6) }, "f20f5cfe"},
		{"divsd xmm0, xmm1", func(a *Asm) { a.SseRR(DIVSD, 0, 1) }, "f20f5ec1"},
		{"cvtsd2ss xmm0, xmm0", func(a *Asm) { a.SseRR(CVTSD2SS, 0, 0) }, "f20f5ac0"},
		{"cvtss2sd xmm1, xmm1", func(a *Asm) { a.SseRR(CVTSS2SD, 1, 1) }, "f30f5ac9"},
		{"cvtsi2sd xmm0, eax", func(a *Asm) { a.SseRR(CVTSI2SD, 0, 0) }, "f20f2ac0"},
		{"cvtsi2sd xmm1, dword ptr [ebp-4]", func(a *Asm) { a.SseRM(CVTSI2SD, 1, At(EBP, -4)) }, "f20f2a4dfc"},
		{"cvttsd2si eax, xmm1", func(a *Asm) { a.SseRR(CVTTSD2SI, 0, 1) }, "f20f2cc1"},
		{"ucomisd xmm0, xmm1", func(a *Asm) { a.SseRR(UCOMISD, 0, 1) }, "660f2ec1"},
		{"andpd xmm0, xmmword ptr [ebp-32]", func(a *Asm) { a.SseRM(ANDPD, 0, At(EBP, -32)) }, "660f5445e0"},
		{"xorpd xmm1, xmm1", func(a *Asm) { a.SseRR(XORPD, 1, 1) }, "660f57c9"},
		{"movdqu xmm0, xmmword ptr [eax]", func(a *Asm) { a.SseRM(MOVDQU, 0, At(EAX, 0)) }, "f30f6f00"},
		{"movdqu xmmword ptr [ecx+16], xmm1", func(a *Asm) { a.SseRM(MOVDQUst, 1, At(ECX, 16)) }, "f30f7f4910"},
		{"pcmpeqb xmm0, xmm1", func(a *Asm) { a.SseRR(PCMPEQB, 0, 1) }, "660f74c1"},
		{"pmovmskb eax, xmm0", func(a *Asm) { a.SseRR(PMOVMSKB, 0, 0) }, "660fd7c0"},
		{"pand xmm0, xmm1", func(a *Asm) { a.SseRR(PAND, 0, 1) }, "660fdbc1"},
		{"pandn xmm1, xmm0", func(a *Asm) { a.SseRR(PANDN, 1, 0) }, "660fdfc8"},
		{"por xmm2, xmm3", func(a *Asm) { a.SseRR(POR, 2, 3) }, "660febd3"},
		{"pxor xmm3, xmm3", func(a *Asm) { a.SseRR(PXOR, 3, 3) }, "660fefdb"},
		{"fld dword ptr [esp]", func(a *Asm) { a.X87M(FLD32, At(ESP, 0)) }, "d90424"},
		{"fstp dword ptr [ebp-4]", func(a *Asm) { a.X87M(FSTP32, At(EBP, -4)) }, "d95dfc"},
		{"fldcw word ptr [esp+2]", func(a *Asm) { a.X87M(FLDCW, At(ESP, 2)) }, "d96c2402"},
		{"fnstcw word ptr [esp]", func(a *Asm) { a.X87M(FNSTCW, At(ESP, 0)) }, "d93c24"},
		{"fld qword ptr [esp]", func(a *Asm) { a.X87M(FLD64, At(ESP, 0)) }, "dd0424"},
		{"fstp qword ptr [ebp-8]", func(a *Asm) { a.X87M(FSTP64, At(EBP, -8)) }, "dd5df8"},
		{"fild qword ptr [eax]", func(a *Asm) { a.X87M(FILD64, At(EAX, 0)) }, "df28"},
		{"fistp qword ptr [ecx+8]", func(a *Asm) { a.X87M(FISTP64, At(ECX, 8)) }, "df7908"},
		{"frndint", func(a *Asm) { a.Frndint() }, "d9fc"},
		{"mov byte ptr [ebp-1], -3", func(a *Asm) { a.StoreI8(At(EBP, -1), -3) }, "c645fffd"},
		{"mov word ptr [eax+2], 1000", func(a *Asm) { a.StoreI16(At(EAX, 2), 1000) }, "66c74002e803"},
		{"fstp st(0)", func(a *Asm) { a.FstpST0() }, "ddd8"},
		{"setp al", func(a *Asm) { a.Setcc(CondP, EAX) }, "0f9ac0"},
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
	// Adressen von Marken (prozedurale Werte) und nachträgliche Sprünge
	var c Asm
	l := c.NewLabel()
	c.MovRLabel(ECX, l) // B9 imm32
	c.PushLabel(l)      // 68 imm32
	at := len(c.B)
	c.Nop5()
	c.Bind(l)
	c.Ret(0)
	c.PatchJmp(at, l)
	if err := c.Finish(); err != nil {
		t.Fatal(err)
	}
	want = "b90f000000" + "680f000000" + "e900000000" + "c3"
	if got := hex.EncodeToString(c.B); got != want {
		t.Errorf("%s, want %s", got, want)
	}
	if len(c.Relocs) != 2 || c.Relocs[0] != (Reloc{1, Abs32, TextSym}) || c.Relocs[1] != (Reloc{6, Abs32, TextSym}) {
		t.Errorf("Relocs %v", c.Relocs)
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
	a.CallSym("kernel32.dll!ExitProcess")  // FF 15 [disp32]
	a.JmpSym("kernel32.dll!WriteFile")     // FF 25 [disp32]
	a.SseRM(MOVSD, 0, SymAt("$rdata", 16)) // F2 0F 10 05 [disp32]
	a.Load(EAX, SymAt("$rdata", 8).Off(4)) // 8B 05 [disp32]
	a.SseRM(ANDPD, 1, Mem{Base: EBP, HasBase: true, Sym: "s"})
	want := "ff1500000000" + "ff2500000000" + "f20f100510000000" + "8b050c000000" + "660f548d00000000"
	if got := hex.EncodeToString(a.B); got != want {
		t.Errorf("%s, want %s", got, want)
	}
	wantRel := []Reloc{{2, Abs32, "kernel32.dll!ExitProcess"}, {8, Abs32, "kernel32.dll!WriteFile"},
		{16, Abs32, "$rdata"}, {22, Abs32, "$rdata"}, {30, Abs32, "s"}}
	if len(a.Relocs) != len(wantRel) {
		t.Fatalf("Relocs %v", a.Relocs)
	}
	for i, r := range wantRel {
		if a.Relocs[i] != r {
			t.Errorf("Reloc %d: %+v, want %+v", i, a.Relocs[i], r)
		}
	}
}
