package main

import (
	"bufio"
	"io"
	"os"
)

// terminal ist stdin als Terminal bzw. Konsole (term_*.go).
type terminal interface {
	// Raw schaltet in den Raw-Mode, falls Key ihn braucht: Tasten ohne Enter
	// und ohne Echo. Strg+C bleibt ein Signal und die Ausgabe unverändert
	// (\n wird weiter zu \r\n), damit ein Programm, das gerade rechnet,
	// abbrechbar bleibt.
	Raw() error
	// Restore stellt den Zustand vor dem ersten Raw wieder her; jederzeit
	// aufrufbar, auch aus dem Signal-Handler.
	Restore()
	// Read liest wie os.Stdin (Zeilenmodus).
	Read(p []byte) (int, error)
	// Key wartet auf die nächste Taste (im Raw-Mode) und liefert ihre Bytes
	// im Format der Tastatur-Datei: ein Byte bzw. ein UTF-8-Zeichen, nil
	// für eine Taste ohne Zeichen (Pfeile …). Was danach getippt ist,
	// bleibt im Terminal und geht an ein folgendes Read.
	Key() ([]byte, error)
	// Ready meldet ohne Warten, ob Key eine Taste liefern würde.
	Ready() bool
}

// hostIO verbindet stdin des Hosts mit dem Programm (Etappe 44): die Eingabe
// für Read/ReadLn (Stdin) und die Tastatur für ReadKey/KeyPressed (Keyboard)
// lesen denselben Strom. Ist stdin ein Terminal, schaltet der erste
// Tastaturzugriff in den Raw-Mode und das nächste Lesen von stdin zurück in
// den Zeilenmodus. Sonst (Pipe, Datei) nimmt die Tastatur das nächste Byte
// und stdin höchstens eine Zeile je Read, damit die Tasten nicht im Puffer
// von Input verschwinden.
type hostIO struct {
	term terminal
	raw  bool
	key  []byte // ausstehende Bytes der letzten Taste (Terminal)

	in   *bufio.Reader // ohne Terminal
	file *os.File      // ohne Terminal: stdin, falls eine Datei (für Ready)
}

func newHostIO(stdin io.Reader) *hostIO {
	if stdin == nil {
		stdin = eofReader{}
	}
	h := &hostIO{}
	if f, ok := stdin.(*os.File); ok {
		if t := openTerminal(f); t != nil {
			h.term = t
			return h
		}
		h.file = f
	}
	h.in = bufio.NewReader(stdin)
	return h
}

type eofReader struct{}

func (eofReader) Read([]byte) (int, error) { return 0, io.EOF }

// restore beendet den Raw-Mode (Programmende, Abbruch).
func (h *hostIO) restore() {
	if h.term != nil && h.raw {
		h.term.Restore()
		h.raw = false
	}
}

// stdin liefert den Leser für runner.Options.Stdin.
func (h *hostIO) stdin() io.Reader { return stdinReader{h} }

type stdinReader struct{ h *hostIO }

func (r stdinReader) Read(p []byte) (int, error) {
	h := r.h
	if h.term != nil {
		h.restore()
		return h.term.Read(p)
	}
	n := 0
	for n < len(p) {
		b, err := h.in.ReadByte()
		if err != nil {
			if n > 0 {
				return n, nil
			}
			return 0, err
		}
		p[n] = b
		n++
		if b == '\n' || h.in.Buffered() == 0 {
			break // höchstens eine Zeile, und nicht auf mehr warten
		}
	}
	return n, nil
}

// Read liefert Tastendrücke (runner.Keyboard).
func (h *hostIO) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if h.term == nil {
		b, err := h.in.ReadByte()
		if err != nil {
			return 0, err
		}
		p[0] = b
		return 1, nil
	}
	if err := h.enterRaw(); err != nil {
		return 0, err
	}
	for len(h.key) == 0 {
		k, err := h.term.Key()
		if err != nil {
			return 0, err
		}
		h.key = k
	}
	n := copy(p, h.key)
	h.key = h.key[n:]
	return n, nil
}

// Ready meldet, ob eine Taste bereitsteht (runner.Keyboard).
func (h *hostIO) Ready() bool {
	if h.term == nil {
		if h.in.Buffered() > 0 || h.file == nil {
			return true
		}
		return fileReady(h.file)
	}
	if len(h.key) > 0 {
		return true
	}
	if h.enterRaw() != nil {
		return true // Read meldet den Fehler
	}
	return h.term.Ready()
}

func (h *hostIO) enterRaw() error {
	if h.raw {
		return nil
	}
	if err := h.term.Raw(); err != nil {
		return err
	}
	h.raw = true
	return nil
}

// byteKey liest eine Taste von einem Terminal mit Escape-Sequenzen (Unix):
// ein Byte, nil für eine Sequenz. Eine Sequenz (Pfeile, Funktionstasten,
// Alt+Taste) kommt mit ESC zugleich an: ESC [ … Endbyte (0x40..0x7E),
// ESC O x, ESC x. Ein ESC allein ist die Taste Esc. Gelesen wird Byte für
// Byte, damit Vorausgetipptes im Terminal bleibt.
func byteKey(r io.Reader, ready func() bool) ([]byte, error) {
	b, err := readByte(r)
	if err != nil {
		return nil, err
	}
	if b != 0x1B || !ready() {
		return []byte{b}, nil
	}
	if b, err = readByte(r); err != nil {
		return nil, err
	}
	switch b {
	case '[':
		for {
			if b, err = readByte(r); err != nil || (b >= 0x40 && b <= 0x7E) {
				return nil, err
			}
		}
	case 'O':
		_, err = readByte(r)
	}
	return nil, err
}

func readByte(r io.Reader) (byte, error) {
	var buf [1]byte
	for {
		n, err := r.Read(buf[:])
		if n == 1 {
			return buf[0], nil
		}
		if err != nil {
			return 0, err
		}
	}
}
