//go:build linux

package tpwa_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/lehrcode/tpwa/compiler"
)

// openPTY öffnet ein Pseudo-Terminal über /dev/ptmx (nur Standardbibliothek).
func openPTY(t *testing.T) (master, slave *os.File) {
	t.Helper()
	m, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("kein Pseudo-Terminal: %v", err)
	}
	var unlock int32
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, m.Fd(), syscall.TIOCSPTLCK, uintptr(unsafe.Pointer(&unlock))); e != 0 {
		m.Close()
		t.Skipf("TIOCSPTLCK: %v", e)
	}
	var n uint32
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, m.Fd(), syscall.TIOCGPTN, uintptr(unsafe.Pointer(&n))); e != 0 {
		m.Close()
		t.Skipf("TIOCGPTN: %v", e)
	}
	s, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		m.Close()
		t.Skipf("Pseudo-Terminal: %v", err)
	}
	return m, s
}

// lflag liefert c_lflag des Terminals (TCGETS über den Master).
func lflag(t *testing.T, f *os.File) uint32 {
	var tio syscall.Termios
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), syscall.TCGETS, uintptr(unsafe.Pointer(&tio))); e != 0 {
		t.Fatalf("TCGETS: %v", e)
	}
	return tio.Lflag
}

// ptyRun startet exe mit einem Pseudo-Terminal als stdin, stdout und stderr.
type ptyRun struct {
	cmd    *exec.Cmd
	master *os.File
	mu     sync.Mutex
	out    bytes.Buffer
	done   chan struct{}
}

func startPTY(t *testing.T, exe []byte) *ptyRun {
	t.Helper()
	path := filepath.Join(t.TempDir(), "prog")
	execMu.Lock()
	err := os.WriteFile(path, exe, 0o755)
	execMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	m, s := openPTY(t)
	r := &ptyRun{master: m, done: make(chan struct{})}
	r.cmd = exec.Command(path)
	r.cmd.Stdin, r.cmd.Stdout, r.cmd.Stderr = s, s, s
	r.cmd.Env = []string{}
	r.cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	execMu.Lock()
	err = r.cmd.Start()
	execMu.Unlock()
	s.Close()
	if err != nil {
		m.Close()
		t.Fatal(err)
	}
	go func() {
		defer close(r.done)
		buf := make([]byte, 4096)
		for {
			n, err := m.Read(buf)
			r.mu.Lock()
			r.out.Write(buf[:n])
			r.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() {
		_ = r.cmd.Process.Kill()
		m.Close()
	})
	return r
}

// waitFor wartet, bis die Ausgabe s enthält.
func (r *ptyRun) waitFor(t *testing.T, s string) {
	t.Helper()
	for range 500 {
		r.mu.Lock()
		ok := strings.Contains(r.out.String(), s)
		r.mu.Unlock()
		if ok {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	t.Fatalf("Ausgabe ohne %q:\n%q", s, r.out.String())
}

func (r *ptyRun) output() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return strings.ReplaceAll(r.out.String(), "\r\n", "\n")
}

const ptyKeys = `program Tasten;
uses Crt;
var
  C: Char;
  S: string;
begin
  WriteLn('bereit');
  repeat
    C := ReadKey;
    if C = #0 then
      WriteLn('#0 ', Ord(ReadKey))
    else
      WriteLn(Ord(C))
  until C = 'q';
  Write('Zeile: ');
  ReadLn(S);
  WriteLn('[', S, ']');
  repeat until KeyPressed;
  WriteLn('KeyPressed ', Ord(ReadKey))
end.
`

// TestLinuxTerminal: ReadKey und KeyPressed am Terminal (Etappe 56) im
// Raw-Mode ohne Echo, Sondertasten aus Escape-Folgen wie an der Konsole
// unter Windows, ReadLn dazwischen im Zeilenmodus mit Echo; am Ende ist
// das Terminal wieder im alten Zustand. Unter linux64 und linux32.
func TestLinuxTerminal(t *testing.T) { forLinux(t, testTerminal) }

func testTerminal(t *testing.T, target compiler.Target) {
	r := startPTY(t, compileLinux(t, target, ptyKeys))
	r.waitFor(t, "bereit")
	r.master.WriteString("a")
	r.waitFor(t, "97")
	if lflag(t, r.master)&(syscall.ICANON|syscall.ECHO) != 0 {
		t.Error("ReadKey: Terminal nicht im Raw-Mode")
	}
	keys := []string{"\x1b[A", "\x1b[1;5C", "\x1bOP", "\x1b[15~", "\x1b[24;2~", "\x1bx",
		"\x1b", "ä", "\r", "\x7f", "\x1b[Z", "\x1b[3~", "q"}
	for _, k := range keys {
		if _, err := r.master.WriteString(k); err != nil {
			t.Fatal(err)
		}
		time.Sleep(30 * time.Millisecond)
	}
	r.waitFor(t, "Zeile: ")
	r.master.WriteString("hallo welt\r")
	r.waitFor(t, "[hallo welt]")
	r.master.WriteString("z")
	if err := r.cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	<-r.done
	want := `bereit
97
#0 72
#0 116
#0 59
#0 63
#0 136
#0 45
27
195
164
13
8
#0 15
#0 83
113
Zeile: hallo welt
[hallo welt]
KeyPressed 122
`
	if got := r.output(); got != want {
		t.Errorf("Ausgabe:\n%s", diff(want, got))
	}
	if lflag(t, r.master)&(syscall.ICANON|syscall.ECHO) != syscall.ICANON|syscall.ECHO {
		t.Error("Terminal am Ende nicht im alten Zustand")
	}
}

// TestLinuxTerminalInterrupt: Strg+C im Raw-Mode beendet das Programm
// durch SIGINT, vorher stellt der Handler das Terminal wieder her.
func TestLinuxTerminalInterrupt(t *testing.T) { forLinux(t, testTerminalInterrupt) }

func testTerminalInterrupt(t *testing.T, target compiler.Target) {
	r := startPTY(t, compileLinux(t, target, ptyKeys))
	r.waitFor(t, "bereit")
	r.master.WriteString("a")
	r.waitFor(t, "97")
	r.master.WriteString("\x03")
	err := r.cmd.Wait()
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		t.Fatalf("Ende: %v", err)
	}
	if ws, ok := ee.Sys().(syscall.WaitStatus); !ok || !ws.Signaled() || ws.Signal() != syscall.SIGINT {
		t.Errorf("Ende: %v, erwartet SIGINT", err)
	}
	if lflag(t, r.master)&(syscall.ICANON|syscall.ECHO) != syscall.ICANON|syscall.ECHO {
		t.Error("Terminal nach Strg+C nicht im alten Zustand")
	}
}
