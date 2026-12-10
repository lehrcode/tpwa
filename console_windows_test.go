//go:build windows

package tpwa_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"
	"unsafe"

	"github.com/lehrcode/tpwa/compiler"
)

// Pseudokonsole (ConPTY) für den Test der Tastatur unter Windows (Etappe 44).
var (
	conKernel32             = syscall.NewLazyDLL("kernel32.dll")
	procCreatePseudoConsole = conKernel32.NewProc("CreatePseudoConsole")
	procClosePseudoConsole  = conKernel32.NewProc("ClosePseudoConsole")
	procInitAttrList        = conKernel32.NewProc("InitializeProcThreadAttributeList")
	procUpdateAttr          = conKernel32.NewProc("UpdateProcThreadAttribute")
	procDeleteAttrList      = conKernel32.NewProc("DeleteProcThreadAttributeList")
)

type startupInfoEx struct {
	syscall.StartupInfo
	AttributeList *byte
}

// winKey liefert einen Tastendruck (gedrückt und losgelassen) im
// win32-input-mode: ESC [ Vk ; Sc ; Uc ; Kd ; Cs ; Rc _.
func winKey(vk, sc, uc, cs, rc int) string {
	return fmt.Sprintf("\x1b[%d;%d;%d;1;%d;%d_\x1b[%d;%d;%d;0;%d;1_", vk, sc, uc, cs, rc, vk, sc, uc, cs)
}

// runPseudoConsole startet exe mit args im Verzeichnis dir in einer
// Pseudokonsole, schreibt
// input als Eingabe und wartet höchstens timeoutMS auf das Ende.
func runPseudoConsole(t *testing.T, dir, exe string, args []string, input string, timeoutMS uint32) {
	t.Helper()
	if err := procCreatePseudoConsole.Find(); err != nil {
		t.Skip("keine Pseudokonsole:", err)
	}
	var inR, inW, outR, outW syscall.Handle
	if err := syscall.CreatePipe(&inR, &inW, nil, 0); err != nil {
		t.Fatal(err)
	}
	if err := syscall.CreatePipe(&outR, &outW, nil, 0); err != nil {
		t.Fatal(err)
	}
	defer syscall.CloseHandle(inW)
	defer syscall.CloseHandle(outR)
	var hpc uintptr
	size := uintptr(80) | uintptr(25)<<16 // COORD als Wert
	if hr, _, _ := procCreatePseudoConsole.Call(size, uintptr(inR), uintptr(outW), 0, uintptr(unsafe.Pointer(&hpc))); hr != 0 {
		t.Fatalf("CreatePseudoConsole: %#x", hr)
	}
	syscall.CloseHandle(inR)
	syscall.CloseHandle(outW)
	// Die Ausgabe der Konsole muss abfließen, sonst blockiert sie.
	done := make(chan struct{})
	go func() {
		defer close(done)
		var buf [4096]byte
		for {
			var n uint32
			if syscall.ReadFile(outR, buf[:], &n, nil) != nil || n == 0 {
				return
			}
		}
	}()
	defer func() {
		procClosePseudoConsole.Call(hpc)
		<-done
	}()

	var n uintptr
	procInitAttrList.Call(0, 1, 0, uintptr(unsafe.Pointer(&n)))
	attr := make([]byte, n)
	if ok, _, err := procInitAttrList.Call(uintptr(unsafe.Pointer(&attr[0])), 1, 0, uintptr(unsafe.Pointer(&n))); ok == 0 {
		t.Fatal("InitializeProcThreadAttributeList:", err)
	}
	defer procDeleteAttrList.Call(uintptr(unsafe.Pointer(&attr[0])))
	const procThreadAttributePseudoconsole = 0x00020016
	if ok, _, err := procUpdateAttr.Call(uintptr(unsafe.Pointer(&attr[0])), 0, procThreadAttributePseudoconsole,
		hpc, unsafe.Sizeof(hpc), 0, 0); ok == 0 {
		t.Fatal("UpdateProcThreadAttribute:", err)
	}
	var si startupInfoEx
	si.Cb = uint32(unsafe.Sizeof(si))
	si.AttributeList = &attr[0]
	// Ohne STARTF_USESTDHANDLES (mit leeren Handles) erbte das Kind die
	// umgeleiteten Handles von go test statt der Pseudokonsole.
	si.Flags = syscall.STARTF_USESTDHANDLES
	cmd := syscall.EscapeArg(exe)
	for _, a := range args {
		cmd += " " + syscall.EscapeArg(a)
	}
	var pi syscall.ProcessInformation
	const extendedStartupinfoPresent = 0x00080000
	if err := syscall.CreateProcess(nil, syscall.StringToUTF16Ptr(cmd), nil, nil, false,
		extendedStartupinfoPresent, nil, syscall.StringToUTF16Ptr(dir), &si.StartupInfo, &pi); err != nil {
		t.Fatal("CreateProcess:", err)
	}
	runtime.KeepAlive(attr)
	defer syscall.CloseHandle(pi.Process)
	defer syscall.CloseHandle(pi.Thread)
	var w uint32
	if err := syscall.WriteFile(inW, []byte(input), &w, nil); err != nil {
		t.Fatal(err)
	}
	if ev, _ := syscall.WaitForSingleObject(pi.Process, timeoutMS); ev != syscall.WAIT_OBJECT_0 {
		syscall.TerminateProcess(pi.Process, 1)
		t.Fatal("Programm endet nicht (Tasten nicht angekommen?)")
	}
}

const consoleProg = `program Konsole;
uses Crt;
var
  F: Text;
  I: Integer;
  S: string;
  W: WideChar;
begin
  Assign(F, ParamStr(1));
  Rewrite(F);
  repeat until KeyPressed;
  WriteLn(F, 'KeyPressed: ', KeyPressed);
  for I := 1 to 32 do
    Write(F, Ord(ReadKey), ' ');
  WriteLn(F);
  W := ReadKey;
  WriteLn(F, 'W: ', Ord(W));
  ReadLn(S);
  WriteLn(F, 'Zeile: ', S);
  Close(F)
end.
`

// TestConsoleKeys prüft ReadKey, KeyPressed und ReadLn unter win32 und win64
// mit Tastenereignissen der Konsole (Pseudokonsole, nicht unter Wine).
func TestConsoleKeys(t *testing.T) {
	const (
		shift    = 0x10
		lctrl    = 0x08
		lalt     = 0x02
		altGr    = 0x01 | 0x08 // rechte Alt-Taste und Strg
		enhanced = 0x100
	)
	input := winKey(0x41, 30, 'a', 0, 1) + // a
		winKey(0xDE, 40, 'ä', 0, 1) + // ä
		winKey(0x51, 16, '@', altGr, 1) + // AltGr+Q
		"\x1b[16;42;0;1;16;1_" + // Shift allein (nur gedrückt)
		winKey(0x26, 72, 0, enhanced, 1) + // Pfeil hoch
		winKey(0x25, 75, 0, lctrl|enhanced, 1) + // Strg+Pfeil links
		winKey(0x7A, 87, 0, 0, 1) + // F11
		winKey(0x70, 59, 0, shift, 1) + // Shift+F1
		winKey(0x58, 45, 'x', lalt, 1) + // Alt+X
		winKey(0x42, 48, 'b', 0, 3) + // b, dreimal wiederholt
		winKey(0x09, 15, 9, shift, 1) + // Shift+Tab
		winKey(0x08, 14, 127, lctrl, 1) + // Strg+Rücktaste
		winKey(0x32, 3, 0, lctrl, 1) + // Strg+2
		winKey(0x1B, 1, 27, 0, 1) + // Esc
		winKey(0x0D, 28, 13, 0, 1) + // Enter
		winKey(0x7B, 88, 0, lctrl, 1) + // Strg+F12
		winKey(0x26, 72, 0, lalt|enhanced, 1) + // Alt+Pfeil hoch
		winKey(0x24, 71, 0, lctrl|enhanced, 1) + // Strg+Pos1
		winKey(0x31, 2, '1', lalt, 1) + // Alt+1
		winKey(0x45, 18, '€', altGr, 1) + // AltGr+E (WideChar)
		"Hallo\r"
	want := "KeyPressed: TRUE\n" +
		"97 195 164 64 0 72 0 115 0 133 0 84 0 45 98 98 98 0 15 127 0 3 27 13 0 138 0 152 0 119 0 120 \n" +
		"W: 8364\nZeile: Hallo\n"
	for _, tc := range []struct {
		name   string
		target compiler.Target
	}{{"win32", compiler.TargetWin32}, {"win64", compiler.TargetWin64}} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := compiler.Compile(t.Context(), "konsole.pas", compiler.Options{
				Target: tc.target,
				FS:     fstest.MapFS{"konsole.pas": {Data: []byte(consoleProg)}},
			})
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			exe := filepath.Join(dir, "konsole.exe")
			out := filepath.Join(dir, "ausgabe.txt")
			if err := os.WriteFile(exe, res.Exe, 0o755); err != nil {
				t.Fatal(err)
			}
			runPseudoConsole(t, dir, exe, []string{out}, input, 20000)
			got, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			if s := strings.ReplaceAll(string(got), "\r\n", "\n"); s != want {
				t.Errorf("Ausgabe:\n%s\nerwartet:\n%s", s, want)
			}
		})
	}
}

const runProg = `program Lauf;
uses Crt;
var
  F: Text;
  S: string;
  W: WideChar;
begin
  Assign(F, 'ausgabe.txt');
  Rewrite(F);
  Write(F, Ord(ReadKey), ' ');
  W := ReadKey;
  Write(F, Ord(W), ' ', Ord(ReadKey), ' ');
  WriteLn(F, Ord(ReadKey));
  ReadLn(S);
  WriteLn(F, 'Zeile: ', S);
  Write(F, Ord(ReadKey), ' ');
  WriteLn(F, Ord(ReadKey));
  Close(F)
end.
`

// TestPascalRunConsole prüft pascal run an einer Konsole (Pseudokonsole):
// Tasten im Raw-Mode ohne Sondertasten, danach ReadLn im Zeilenmodus mit
// den vorausgetippten Zeichen, dann wieder Tasten.
func TestPascalRunConsole(t *testing.T) {
	if testing.Short() {
		t.Skip("baut cmd/pascal")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "pascal.exe")
	if out, err := exec.Command("go", "build", "-o", exe, "./cmd/pascal").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(dir, "lauf.pas"), []byte(runProg), 0o644); err != nil {
		t.Fatal(err)
	}
	input := "1" +
		winKey(0x26, 72, 0, 0x100, 1) + // Pfeil hoch: kein Zeichen, entfällt
		"\u00e4" + // ä als WideChar
		winKey(0x1B, 1, 27, 0, 1) + // Esc
		"\r" + // Enter
		"Hallo\r" + // vorausgetippt: geht an ReadLn
		winKey(0x08, 14, 8, 0, 1) + // Rücktaste
		winKey(0x5A, 44, 26, 0x08, 1) // Strg+Z
	runPseudoConsole(t, dir, exe, []string{"run", "lauf.pas"}, input, 60000)
	got, err := os.ReadFile(filepath.Join(dir, "ausgabe.txt"))
	if err != nil {
		t.Fatal(err)
	}
	want := "49 228 27 13\nZeile: Hallo\n8 26\n"
	if s := strings.ReplaceAll(string(got), "\r\n", "\n"); s != want {
		t.Errorf("Ausgabe %q, want %q", s, want)
	}
}
