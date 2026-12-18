package amd64

import (
	"encoding/binary"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lehrcode/tpwa/compiler/internal/native"
)

// TestEncode prüft jeden x86-64-Befehl gegen seine Kodierung aus dem
// Intel-Handbuch (inkl. REX W/R/X/B, r8..r15, xmm8..xmm15, spl/bpl/sil/dil,
// rsp/r12, rbp/r13, SIB und RIP-relativer Adressierung).
func TestEncode(t *testing.T) {
	cases := []struct {
		asm  string
		emit func(a *Asm)
		want string
	}{
		// Datentransport: Immediates & Register
		{"mov eax, 1", func(a *Asm) { a.MovRI32(RAX, 1) }, "b801000000"},
		{"mov r8d, 1", func(a *Asm) { a.MovRI32(R8, 1) }, "41b801000000"},
		{"mov r15d, -2", func(a *Asm) { a.MovRI32(R15, -2) }, "41bffeffffff"},
		{"mov rax, 0x1122334455667788", func(a *Asm) { a.MovRI64(RAX, 0x1122334455667788) }, "48b88877665544332211"},
		{"mov r12, -1", func(a *Asm) { a.MovRI64(R12, -1) }, "49bcffffffffffffffff"},
		{"mov rcx, -1 (sign imm32)", func(a *Asm) { a.MovRI64Sign(RCX, -1) }, "48c7c1ffffffff"},
		{"mov r10, 42 (sign imm32)", func(a *Asm) { a.MovRI64Sign(R10, 42) }, "49c7c22a000000"},
		{"mov ebx, eax", func(a *Asm) { a.MovRR32(RBX, RAX) }, "89c3"},
		{"mov r9d, r10d", func(a *Asm) { a.MovRR32(R9, R10) }, "4589d1"},
		{"mov rbp, rsp", func(a *Asm) { a.MovRR64(RBP, RSP) }, "4889e5"},
		{"mov r11, rax", func(a *Asm) { a.MovRR64(R11, RAX) }, "4989c3"},
		{"mov rdi, r14", func(a *Asm) { a.MovRR64(RDI, R14) }, "4c89f7"},

		// Speicheradressierung: Base, Disp, RSP/R12, RBP/R13, SIB, RIP-relativ
		{"mov eax, [rbp-4]", func(a *Asm) { a.Load32(RAX, At(RBP, -4)) }, "8b45fc"},
		{"mov rax, [rbp+16]", func(a *Asm) { a.Load64(RAX, At(RBP, 16)) }, "488b4510"},
		{"mov r8, [rbp+0]", func(a *Asm) { a.Load64(R8, At(RBP, 0)) }, "4c8b4500"},
		{"mov r9, [r13+0]", func(a *Asm) { a.Load64(R9, At(R13, 0)) }, "4d8b4d00"},
		{"mov rax, [rsp]", func(a *Asm) { a.Load64(RAX, At(RSP, 0)) }, "488b0424"},
		{"mov rax, [rsp+32]", func(a *Asm) { a.Load64(RAX, At(RSP, 32)) }, "488b442420"},
		{"mov rax, [r12]", func(a *Asm) { a.Load64(RAX, At(R12, 0)) }, "498b0424"},
		{"mov r15, [r12+256]", func(a *Asm) { a.Load64(R15, At(R12, 256)) }, "4d8bbc2400010000"},
		{"mov rax, [rcx+r12*8+16]", func(a *Asm) { a.Load64(RAX, At(RCX, 16).WithIndex(R12, 8)) }, "4a8b44e110"},
		{"mov r10, [r8+r9*4-8]", func(a *Asm) { a.Load64(R10, At(R8, -8).WithIndex(R9, 4)) }, "4f8b5488f8"},
		{"mov rax, [rip+0x10]", func(a *Asm) { a.Load64(RAX, RipSym("x", 0x10)) }, "488b0510000000"},
		{"mov r8, [rip+0]", func(a *Asm) { a.Load64(R8, RipSym("x", 0)) }, "4c8b0500000000"},

		// Stores (8, 16, 32, 64 Bit & Immediates)
		{"mov [rbp-8], rax", func(a *Asm) { a.Store64(At(RBP, -8), RAX) }, "488945f8"},
		{"mov [rcx+4], r8d", func(a *Asm) { a.Store32(At(RCX, 4), R8) }, "44894104"},
		{"mov word [rcx+2], ax", func(a *Asm) { a.Store16(At(RCX, 2), RAX) }, "66894102"},
		{"mov word [r8], r9w", func(a *Asm) { a.Store16(At(R8, 0), R9) }, "66458908"},
		{"mov byte [rcx], al", func(a *Asm) { a.Store8(At(RCX, 0), RAX) }, "8801"},
		{"mov byte [rcx], sil", func(a *Asm) { a.Store8(At(RCX, 0), RSI) }, "408831"},
		{"mov byte [rcx], dil", func(a *Asm) { a.Store8(At(RCX, 0), RDI) }, "408839"},
		{"mov byte [r8], r9b", func(a *Asm) { a.Store8(At(R8, 0), R9) }, "458808"},
		{"mov byte [rbp-1], -3", func(a *Asm) { a.StoreI8(At(RBP, -1), -3) }, "c645fffd"},
		{"mov word [rax+2], 1000", func(a *Asm) { a.StoreI16(At(RAX, 2), 1000) }, "66c74002e803"},
		{"mov dword [rbp-4], 7", func(a *Asm) { a.StoreI32(At(RBP, -4), 7) }, "c745fc07000000"},
		{"mov dword [rip+x], 7", func(a *Asm) { a.StoreI32(RipSym("x", 0), 7) }, "c705fcffffff07000000"},
		{"mov qword [rbp-8], -1", func(a *Asm) { a.StoreI64(At(RBP, -8), -1) }, "48c745f8ffffffff"},
		{"mov qword [rip+x], 0", func(a *Asm) { a.StoreI64(RipSym("x", 0), 0) }, "48c705fcffffff00000000"},

		// Movzx / Movsx / Movsxd
		{"movzx eax, byte [rax+3]", func(a *Asm) { a.Movzx8(RAX, At(RAX, 3)) }, "0fb64003"},
		{"movzx r8d, byte [r9]", func(a *Asm) { a.Movzx8(R8, At(R9, 0)) }, "450fb601"},
		{"movsx eax, byte [rbp-1]", func(a *Asm) { a.Movsx8(RAX, At(RBP, -1)) }, "0fbe45ff"},
		{"movsx rax, byte [rbp-1]", func(a *Asm) { a.Movsx8_64(RAX, At(RBP, -1)) }, "480fbe45ff"},
		{"movzx eax, word [rax]", func(a *Asm) { a.Movzx16(RAX, At(RAX, 0)) }, "0fb700"},
		{"movsx ecx, word [rbx+6]", func(a *Asm) { a.Movsx16(RCX, At(RBX, 6)) }, "0fbf4b06"},
		{"movsx rcx, word [rbx+6]", func(a *Asm) { a.Movsx16_64(RCX, At(RBX, 6)) }, "480fbf4b06"},
		{"movsxd rax, dword [rbp-4]", func(a *Asm) { a.Movsxd(RAX, At(RBP, -4)) }, "486345fc"},
		{"movzx eax, sil", func(a *Asm) { a.MovzxRR8(RAX, RSI) }, "400fb6c6"},
		{"movsx eax, dil", func(a *Asm) { a.MovsxRR8(RAX, RDI) }, "400fbec7"},
		{"movsx rax, sil", func(a *Asm) { a.MovsxRR8_64(RAX, RSI) }, "480fbec6"},
		{"movzx eax, r8w", func(a *Asm) { a.MovzxRR16(RAX, R8) }, "410fb7c0"},
		{"movsx eax, cx", func(a *Asm) { a.MovsxRR16(RAX, RCX) }, "0fbfc1"},
		{"movsx r8, r9w", func(a *Asm) { a.MovsxRR16_64(R8, R9) }, "4d0fbfc1"},
		{"movsxd rax, ecx", func(a *Asm) { a.MovsxdRR(RAX, RCX) }, "4863c1"},
		{"movsxd r10, r11d", func(a *Asm) { a.MovsxdRR(R10, R11) }, "4d63d3"},

		// Lea, Push, Pop
		{"lea rax, [rbp-16]", func(a *Asm) { a.Lea(RAX, At(RBP, -16)) }, "488d45f0"},
		{"lea rsp, [rbp+0]", func(a *Asm) { a.Lea(RSP, At(RBP, 0)) }, "488d6500"},
		{"lea rcx, [rip+data]", func(a *Asm) { a.Lea(RCX, RipSym("data", 0)) }, "488d0d00000000"},
		{"push rbp", func(a *Asm) { a.PushR(RBP) }, "55"},
		{"push r12", func(a *Asm) { a.PushR(R12) }, "4154"},
		{"pop rbp", func(a *Asm) { a.PopR(RBP) }, "5d"},
		{"pop r15", func(a *Asm) { a.PopR(R15) }, "415f"},
		{"push -11", func(a *Asm) { a.PushI(-11) }, "6af5"},
		{"push 1000", func(a *Asm) { a.PushI(1000) }, "68e8030000"},

		// ALU 32 & 64 Bit
		{"add eax, ecx", func(a *Asm) { a.AluRR32(ADD, RAX, RCX) }, "01c8"},
		{"sub rax, rcx", func(a *Asm) { a.AluRR64(SUB, RAX, RCX) }, "4829c8"},
		{"xor r8d, r8d", func(a *Asm) { a.AluRR32(XOR, R8, R8) }, "4531c0"},
		{"cmp r10, r11", func(a *Asm) { a.AluRR64(CMP, R10, R11) }, "4d39da"},
		{"sub rsp, 32", func(a *Asm) { a.AluRI64(SUB, RSP, 32) }, "4883ec20"},
		{"sub rsp, 4096", func(a *Asm) { a.AluRI64(SUB, RSP, 4096) }, "4881ec00100000"},
		{"add r9d, 5", func(a *Asm) { a.AluRI32(ADD, R9, 5) }, "4183c105"},
		{"and eax, 255", func(a *Asm) { a.AluRI32(AND, RAX, 255) }, "81e0ff000000"},
		{"cmp rsp, [rip+lim]", func(a *Asm) { a.AluRM64(CMP, RSP, RipSym("lim", 0)) }, "483b2500000000"},
		{"add eax, [rbp-4]", func(a *Asm) { a.AluRM32(ADD, RAX, At(RBP, -4)) }, "0345fc"},
		{"add [rbp-8], r8", func(a *Asm) { a.AluMR(ADD, At(RBP, -8), R8, 8) }, "4c0145f8"},
		{"sub byte [rax], sil", func(a *Asm) { a.AluMR(SUB, At(RAX, 0), RSI, 1) }, "402830"},
		{"cmp qword [rbp-8], 5", func(a *Asm) { a.AluMI(CMP, At(RBP, -8), 5, 8) }, "48837df805"},
		{"cmp dword [rip+x], 5", func(a *Asm) { a.AluMI(CMP, RipSym("x", 0), 5, 4) }, "833dffffffff05"},
		{"inc eax", func(a *Asm) { a.IncR32(RAX, false) }, "ffc0"},
		{"dec r12", func(a *Asm) { a.IncR64(R12, true) }, "49ffcc"},
		{"inc qword [rbp-8]", func(a *Asm) { a.IncM(At(RBP, -8), 8, false) }, "48ff45f8"},

		// Mul / Div / Shift / Neg / Not / Test / Setcc / Cmovcc
		{"imul eax, ecx", func(a *Asm) { a.Imul32(RAX, RCX) }, "0fafc1"},
		{"imul rax, r8", func(a *Asm) { a.Imul64(RAX, R8) }, "490fafc0"},
		{"imul r10, [rbp-8]", func(a *Asm) { a.ImulRM64(R10, At(RBP, -8)) }, "4c0faf55f8"},
		{"imul rax, rcx, 10", func(a *Asm) { a.ImulRRI64(RAX, RCX, 10) }, "486bc10a"},
		{"imul r8d, r9d, 1000", func(a *Asm) { a.ImulRRI32(R8, R9, 1000) }, "4569c1e8030000"},
		{"mul rcx", func(a *Asm) { a.MulR64(RCX) }, "48f7e1"},
		{"imul r8", func(a *Asm) { a.ImulR64(R8) }, "49f7e8"},
		{"div ecx", func(a *Asm) { a.Div32(RCX) }, "f7f1"},
		{"div r9", func(a *Asm) { a.Div64(R9) }, "49f7f1"},
		{"idiv ecx", func(a *Asm) { a.Idiv32(RCX) }, "f7f9"},
		{"idiv r10", func(a *Asm) { a.Idiv64(R10) }, "49f7fa"},
		{"cdq", func(a *Asm) { a.Cdq() }, "99"},
		{"cqo", func(a *Asm) { a.Cqo() }, "4899"},
		{"neg eax", func(a *Asm) { a.Neg32(RAX) }, "f7d8"},
		{"neg r11", func(a *Asm) { a.Neg64(R11) }, "49f7db"},
		{"not r8", func(a *Asm) { a.Not64(R8) }, "49f7d0"},
		{"shl eax, 1", func(a *Asm) { a.ShiftRI32(SHL, RAX, 1) }, "d1e0"},
		{"sar rax, 63", func(a *Asm) { a.ShiftRI64(SAR, RAX, 63) }, "48c1f83f"},
		{"shr r8, 3", func(a *Asm) { a.ShiftRI64(SHR, R8, 3) }, "49c1e803"},
		{"shl rax, cl", func(a *Asm) { a.ShiftCL64(SHL, RAX) }, "48d3e0"},
		{"sar r10d, cl", func(a *Asm) { a.ShiftCL32(SAR, R10) }, "41d3fa"},
		{"test eax, eax", func(a *Asm) { a.Test32(RAX, RAX) }, "85c0"},
		{"test r8, r8", func(a *Asm) { a.Test64(R8, R8) }, "4d85c0"},
		{"test rcx, 32", func(a *Asm) { a.TestRI64(RCX, 32) }, "48f7c120000000"},
		{"test [rax], eax", func(a *Asm) { a.TestMR32(At(RAX, 0), RAX) }, "8500"},
		{"sete al", func(a *Asm) { a.Setcc(CondE, RAX) }, "0f94c0"},
		{"setne sil", func(a *Asm) { a.Setcc(CondNE, RSI) }, "400f95c6"},
		{"setl r8b", func(a *Asm) { a.Setcc(CondL, R8) }, "410f9cc0"},
		{"cmove eax, ecx", func(a *Asm) { a.Cmovcc32(CondE, RAX, RCX) }, "0f44c1"},
		{"cmovg r8, r9", func(a *Asm) { a.Cmovcc64(CondG, R8, R9) }, "4d0f4fc1"},

		// Aufrufe, Sprünge, String-Befehle
		{"call rax", func(a *Asm) { a.CallR(RAX) }, "ffd0"},
		{"call r11", func(a *Asm) { a.CallR(R11) }, "41ffd3"},
		{"call [rip+imp]", func(a *Asm) { a.CallSym("imp") }, "ff1500000000"},
		{"jmp [rip+imp]", func(a *Asm) { a.JmpSym("imp") }, "ff2500000000"},
		{"jmp qword [rcx*8+tab]", func(a *Asm) { a.JmpM(Mem{Sym: "tab", Abs: true}.WithIndex(RCX, 8)) }, "ff24cd00000000"},
		{"jmp qword [r9*8+tab+16]", func(a *Asm) { a.JmpM(Mem{Sym: "tab", Disp: 16, Abs: true}.WithIndex(R9, 8)) }, "42ff24cd10000000"},
		{"jmp qword [rcx+rax*8]", func(a *Asm) { a.JmpM(At(RCX, 0).WithIndex(RAX, 8)) }, "ff24c1"},
		{"jmp qword [r11+r12*8]", func(a *Asm) { a.JmpM(At(R11, 0).WithIndex(R12, 8)) }, "43ff24e3"},
		{"jmp r10", func(a *Asm) { a.JmpR(R10) }, "41ffe2"},
		{"ret", func(a *Asm) { a.Ret() }, "c3"},
		{"rep movsb", func(a *Asm) { a.RepMovsb() }, "f3a4"},
		{"rep stosb", func(a *Asm) { a.RepStosb() }, "f3aa"},
		{"cld", func(a *Asm) { a.Cld() }, "fc"},
		{"std", func(a *Asm) { a.Std() }, "fd"},
		{"ud2", func(a *Asm) { a.Ud2() }, "0f0b"},
		{"syscall", func(a *Asm) { a.Syscall() }, "0f05"},

		// SSE2 (inkl. xmm8..xmm15 und 64-Bit REX.W)
		{"movsd xmm0, xmm1", func(a *Asm) { a.SseRR(MOVSD, 0, 1) }, "f20f10c1"},
		{"movsd xmm8, xmm15", func(a *Asm) { a.SseRR(MOVSD, 8, 15) }, "f2450f10c7"},
		{"movsd xmm1, [rbp-8]", func(a *Asm) { a.SseRM(MOVSD, 1, At(RBP, -8)) }, "f20f104df8"},
		{"movsd [rsp], xmm0", func(a *Asm) { a.SseRM(MOVSDst, 0, At(RSP, 0)) }, "f20f110424"},
		{"movsd xmm0, [rip+c]", func(a *Asm) { a.SseRM(MOVSD, 0, RipSym("c", 0)) }, "f20f100500000000"},
		{"movss xmm2, [rax+4]", func(a *Asm) { a.SseRM(MOVSS, 2, At(RAX, 4)) }, "f30f105004"},
		{"movss [rcx], xmm9", func(a *Asm) { a.SseRM(MOVSSst, 9, At(RCX, 0)) }, "f3440f1109"},
		{"movq xmm0, rax", func(a *Asm) { a.SseRR64(MOVQtoX, 0, uint8(RAX)) }, "66480f6ec0"},
		{"movq rax, xmm0", func(a *Asm) { a.SseRR64(MOVQfromX, 0, uint8(RAX)) }, "66480f7ec0"},
		{"movq xmm1, [rbp-8]", func(a *Asm) { a.SseRM(MOVQ, 1, At(RBP, -8)) }, "f30f7e4df8"},
		{"addsd xmm0, xmm1", func(a *Asm) { a.SseRR(ADDSD, 0, 1) }, "f20f58c1"},
		{"subsd xmm10, xmm11", func(a *Asm) { a.SseRR(SUBSD, 10, 11) }, "f2450f5cd3"},
		{"mulsd xmm2, [rbp-16]", func(a *Asm) { a.SseRM(MULSD, 2, At(RBP, -16)) }, "f20f5955f0"},
		{"divsd xmm0, xmm1", func(a *Asm) { a.SseRR(DIVSD, 0, 1) }, "f20f5ec1"},
		{"sqrtsd xmm0, xmm0", func(a *Asm) { a.SseRR(SQRTSD, 0, 0) }, "f20f51c0"},
		{"cvtsi2sd xmm0, eax", func(a *Asm) { a.SseRR(CVTSI2SD, 0, uint8(RAX)) }, "f20f2ac0"},
		{"cvtsi2sd xmm0, rax", func(a *Asm) { a.SseRR64(CVTSI2SD, 0, uint8(RAX)) }, "f2480f2ac0"},
		{"cvtsi2sd xmm8, r9", func(a *Asm) { a.SseRR64(CVTSI2SD, 8, uint8(R9)) }, "f24d0f2ac1"},
		{"cvttsd2si eax, xmm1", func(a *Asm) { a.SseRR(CVTTSD2SI, uint8(RAX), 1) }, "f20f2cc1"},
		{"cvttsd2si rax, xmm1", func(a *Asm) { a.SseRR64(CVTTSD2SI, uint8(RAX), 1) }, "f2480f2cc1"},
		{"cvtsd2si rax, xmm0", func(a *Asm) { a.SseRR64(CVTSD2SI, uint8(RAX), 0) }, "f2480f2dc0"},
		{"ucomisd xmm0, xmm8", func(a *Asm) { a.SseRR(UCOMISD, 0, 8) }, "66410f2ec0"},
		{"movdqu xmm0, [rax]", func(a *Asm) { a.SseRM(MOVDQU, 0, At(RAX, 0)) }, "f30f6f00"},
		{"movdqu [rcx+16], xmm1", func(a *Asm) { a.SseRM(MOVDQUst, 1, At(RCX, 16)) }, "f30f7f4910"},
		{"pand xmm0, xmm1", func(a *Asm) { a.SseRR(PAND, 0, 1) }, "660fdbc1"},
		{"pandn xmm1, xmm0", func(a *Asm) { a.SseRR(PANDN, 1, 0) }, "660fdfc8"},
		{"por xmm2, xmm3", func(a *Asm) { a.SseRR(POR, 2, 3) }, "660febd3"},
		{"pxor xmm3, xmm3", func(a *Asm) { a.SseRR(PXOR, 3, 3) }, "660fefdb"},
		// Etappe 37: weitere Befehle des Codegenerators
		{"orpd xmm1, xmm2", func(a *Asm) { a.SseRR(ORPD, 1, 2) }, "660f56ca"},
		{"movapd xmm0, xmm9", func(a *Asm) { a.SseRR(MOVAPD, 0, 9) }, "66410f28c1"},
		{"andpd xmm2, [rax]", func(a *Asm) { a.SseRM(ANDPD, 2, At(RAX, 0)) }, "660f5410"},
		{"xorpd xmm8, xmm8", func(a *Asm) { a.SseRR(XORPD, 8, 8) }, "66450f57c0"},
		{"cvtsd2ss xmm1, xmm1", func(a *Asm) { a.SseRR(CVTSD2SS, 1, 1) }, "f20f5ac9"},
		{"cvtss2sd xmm0, xmm0", func(a *Asm) { a.SseRR(CVTSS2SD, 0, 0) }, "f30f5ac0"},
		{"pcmpeqb xmm0, xmm2", func(a *Asm) { a.SseRR(PCMPEQB, 0, 2) }, "660f74c2"},
		{"pmovmskb eax, xmm2", func(a *Asm) { a.SseRR(PMOVMSKB, uint8(RAX), 2) }, "660fd7c2"},
		{"pmovmskb r9d, xmm10", func(a *Asm) { a.SseRR(PMOVMSKB, uint8(R9), 10) }, "66450fd7ca"},
		{"cvtsi2sd xmm1, qword [rbp-8]", func(a *Asm) { a.SseRM64(CVTSI2SD, 1, At(RBP, -8)) }, "f2480f2a4df8"},
		{"cvtsi2sd xmm1, dword [rbp-8]", func(a *Asm) { a.SseRM(CVTSI2SD, 1, At(RBP, -8)) }, "f20f2a4df8"},
		{"ucomisd xmm0, [rcx+16]", func(a *Asm) { a.SseRM(UCOMISD, 0, At(RCX, 16)) }, "660f2e4110"},
		{"movdqu xmm4, [rdx+r8]", func(a *Asm) { a.SseRM(MOVDQU, 4, At(RDX, 0).WithIndex(R8, 1)) }, "f3420f6f2402"},
		{"call qword [rbp-16]", func(a *Asm) { a.CallM(At(RBP, -16)) }, "ff55f0"},
		{"call r11", func(a *Asm) { a.CallR(R11) }, "41ffd3"},
		{"mul ecx", func(a *Asm) { a.MulR32(RCX) }, "f7e1"},
		{"imul r8d", func(a *Asm) { a.ImulR32(R8) }, "41f7e8"},
		{"imul eax, [rbp-8]", func(a *Asm) { a.ImulRM32(RAX, At(RBP, -8)) }, "0faf45f8"},
		{"imul r9, [rax]", func(a *Asm) { a.ImulRM64(R9, At(RAX, 0)) }, "4c0faf08"},
		{"sbb eax, eax", func(a *Asm) { a.AluRR32(SBB, RAX, RAX) }, "19c0"},
		{"lea rax, [rax+rax*8]", func(a *Asm) { a.Lea(RAX, At(RAX, 0).WithIndex(RAX, 8)) }, "488d04c0"},
		{"shr r11, 63", func(a *Asm) { a.ShiftRI64(SHR, R11, 63) }, "49c1eb3f"},
		{"sar edx, 1", func(a *Asm) { a.ShiftRI32(SAR, RDX, 1) }, "d1fa"},
		{"std", func(a *Asm) { a.Std() }, "fd"},
		{"cld", func(a *Asm) { a.Cld() }, "fc"},
	}
	for _, c := range cases {
		var a Asm
		c.emit(&a)
		if got := hex.EncodeToString(a.B); got != c.want {
			t.Errorf("%s: got %s, want %s", c.asm, got, c.want)
		}
	}
}

func TestLabelsAndRipRel(t *testing.T) {
	a := Asm{Buf: native.Buf{Relax: true}}
	fn := a.NewLabel()
	end := a.NewLabel()
	a.Lea(RAX, RipLabel(fn)) // 48 8D 05 rel32 (7 Byte)
	a.Jcc(CondE, end)        // 74 rel8 (2 Byte)
	a.Call(fn)               // E8 rel32 (5 Byte)
	a.Bind(end)
	a.Ret() // C3 (1 Byte)
	a.Bind(fn)
	a.Ret()
	if err := a.Finish(); err != nil {
		t.Fatal(err)
	}
	// fn liegt bei Offset 7+2+5+1 = 15.
	// lea rax, [rip+8] (15 - 7 = 8) | je +5 (14 - 9 = 5) | call +1 (15 - 14 = 1) | ret | ret
	want := "488d0508000000" + "7405" + "e801000000" + "c3" + "c3"
	if got := hex.EncodeToString(a.B); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	// Relocations auf RIP-relative Symbole
	var b Asm
	b.CallSym("imp:kernel32.dll!ExitProcess")
	b.StoreI32(RipSym("$data", 16), 99)
	if len(b.Relocs) != 2 || b.Relocs[0] != (Reloc{Off: 2, Kind: Rel32, Sym: "imp:kernel32.dll!ExitProcess"}) ||
		b.Relocs[1] != (Reloc{Off: 8, Kind: Rel32, Sym: "$data"}) {
		t.Fatalf("Relocs %+v", b.Relocs)
	}
	// ImmBytes=4 bei StoreI32: im Puffer steht Disp-4 = 12
	if got := int32(binary.LittleEndian.Uint32(b.B[8:])); got != 12 {
		t.Errorf("StoreI32 RIP-Addend = %d, want 12", got)
	}
}

// TestEncodeObjdump liest alle Befehle aus einem kleinen Testblock mit GNU
// objdump gegen, wenn objdump im PATH vorhanden ist (Etappe 36).
func TestEncodeObjdump(t *testing.T) {
	objdump, err := exec.LookPath("objdump")
	if err != nil {
		t.Skip("objdump nicht installiert")
	}
	var a Asm
	a.PushR(RBP)
	a.MovRR64(RBP, RSP)
	a.AluRI64(SUB, RSP, 48)
	a.MovRI64(RAX, 0x1122334455667788)
	a.AluRR64(ADD, RAX, R8)
	a.Cqo()
	a.Idiv64(R9)
	a.SseRR64(CVTSI2SD, 0, uint8(RAX))
	a.SseRR(ADDSD, 0, 8)
	a.SseRR64(CVTTSD2SI, uint8(RAX), 0)
	a.SseRR(ORPD, 1, 2)
	a.SseRR(MOVAPD, 0, 9)
	a.SseRM64(CVTSI2SD, 1, At(RBP, -8))
	a.SseRR(PMOVMSKB, uint8(R9), 10)
	a.CallM(At(RBP, -16))
	a.ImulRM64(R9, At(RAX, 0))
	a.Lea(RSP, At(RBP, 0))
	a.PopR(RBP)
	a.Ret()

	bin := filepath.Join(t.TempDir(), "code.bin")
	if err := os.WriteFile(bin, a.B, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(objdump, "-D", "-b", "binary", "-m", "i386:x86-64", "-M", "intel", bin).CombinedOutput()
	if err != nil {
		t.Fatalf("objdump: %v\n%s", err, out)
	}
	text := string(out)
	if strings.Contains(text, "(bad)") {
		t.Errorf("ungültiger Befehl laut objdump:\n%s", text)
	}
	for _, want := range []string{"push", "mov", "sub", "add", "cqo", "idiv", "cvtsi2sd", "addsd", "cvttsd2si", "orpd", "movapd", "pmovmskb", "imul", "lea", "pop", "ret"} {
		if !strings.Contains(text, want) {
			t.Errorf("objdump vermisst %q:\n%s", want, text)
		}
	}
}
