//go:build unix

package main

import (
	"os"

	"golang.org/x/sys/unix"
)

type unixTerm struct {
	f    *os.File
	fd   int
	orig unix.Termios
}

// openTerminal liefert stdin als Terminal oder nil.
func openTerminal(f *os.File) terminal {
	fd := int(f.Fd())
	t, err := unix.IoctlGetTermios(fd, ioctlGetTermios)
	if err != nil {
		return nil
	}
	return &unixTerm{f: f, fd: fd, orig: *t}
}

// Raw: wie cfmakeraw, aber mit ISIG (Strg+C bleibt SIGINT) und OPOST
// (\n der Ausgabe wird weiter zu \r\n).
func (t *unixTerm) Raw() error {
	raw := t.orig
	raw.Iflag &^= unix.IGNBRK | unix.BRKINT | unix.PARMRK | unix.ISTRIP | unix.INLCR | unix.IGNCR | unix.ICRNL | unix.IXON
	raw.Lflag &^= unix.ECHO | unix.ECHONL | unix.ICANON | unix.IEXTEN
	raw.Cflag &^= unix.CSIZE | unix.PARENB
	raw.Cflag |= unix.CS8
	raw.Cc[unix.VMIN] = 1
	raw.Cc[unix.VTIME] = 0
	return unix.IoctlSetTermios(t.fd, ioctlSetTermios, &raw)
}

func (t *unixTerm) Restore() {
	_ = unix.IoctlSetTermios(t.fd, ioctlSetTermios, &t.orig)
}

func (t *unixTerm) Read(p []byte) (int, error) { return t.f.Read(p) }

func (t *unixTerm) Key() ([]byte, error) { return byteKey(t.f, t.Ready) }

func (t *unixTerm) Ready() bool { return fileReady(t.f) }

// fileReady meldet über poll ohne Warten, ob f Daten oder das Ende liefert.
func fileReady(f *os.File) bool {
	fds := []unix.PollFd{{Fd: int32(f.Fd()), Events: unix.POLLIN}}
	n, err := unix.Poll(fds, 0)
	return err != nil || n > 0
}
