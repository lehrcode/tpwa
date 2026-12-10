package runner

import (
	"errors"
	"io"
	"io/fs"
	"strings"
	"sync"

	experimentalsys "github.com/tetratelabs/wazero/experimental/sys"
	"github.com/tetratelabs/wazero/experimental/sysfs"
	"github.com/tetratelabs/wazero/sys"
)

// Keyboard liefert die Tastendrücke für ReadKey und KeyPressed der Unit Crt
// (Etappe 44). Der Runner stellt sie dem Programm als Datei KeyboardPath
// bereit und setzt KEYBOARD_IN darauf, wenn Options.Env keinen Wert dafür
// hat.
//
// Die Bytes sind die eines Terminals im Raw-Mode: eine Taste je Byte
// (Strg+A = 1, Enter = 13, Rücktaste = 127 …) oder je UTF-8-Zeichen.
// Escape-Sequenzen (Pfeile, Funktionstasten) versteht Crt nicht; ein
// Keyboard lässt sie besser weg.
type Keyboard interface {
	// Read wartet auf Tastendrücke und liefert ihre Bytes wie io.Reader;
	// io.EOF beendet die Tastatur (ReadKey liefert dann #26). Read soll
	// zurückkehren, wenn der Lauf abgebrochen wird.
	Read(p []byte) (int, error)
	// Ready meldet, ob Read sofort Daten oder das Ende liefern würde
	// (KeyPressed).
	Ready() bool
}

// KeyboardPath ist der Pfad der Tastatur-Datei im Programm.
const KeyboardPath = "/.keyboard"

// keyboardName ist KeyboardPath relativ zur Wurzel.
const keyboardName = ".keyboard"

// keyboardFS legt die Tastatur als Datei .keyboard über das Dateisystem der
// Wurzel. Sie erscheint in keinem Verzeichnis; alles andere geht an base.
type keyboardFS struct {
	experimentalsys.FS
	file *keyboardFile
}

func newKeyboardFS(base experimentalsys.FS, kb Keyboard) *keyboardFS {
	if base == nil {
		base = emptyFS{}
	}
	return &keyboardFS{FS: base, file: &keyboardFile{kb: kb}}
}

// emptyFS ist eine leere Wurzel für die Tastatur, wenn das Programm sonst
// keinen Dateizugriff hat.
type emptyFS struct {
	experimentalsys.UnimplementedFS
}

func (emptyFS) OpenFile(path string, flag experimentalsys.Oflag, perm fs.FileMode) (experimentalsys.File, experimentalsys.Errno) {
	if path == "." || path == "" || path == "/" {
		if flag&(experimentalsys.O_WRONLY|experimentalsys.O_RDWR) != 0 {
			return nil, experimentalsys.EISDIR
		}
		return emptyDir{}, 0
	}
	return nil, experimentalsys.ENOENT
}

func (emptyFS) Stat(path string) (sys.Stat_t, experimentalsys.Errno) {
	if path == "." || path == "" || path == "/" {
		return emptyDirStat, 0
	}
	return sys.Stat_t{}, experimentalsys.ENOENT
}

func (f emptyFS) Lstat(path string) (sys.Stat_t, experimentalsys.Errno) { return f.Stat(path) }

var emptyDirStat = sys.Stat_t{Mode: fs.ModeDir | 0o555, Nlink: 1}

// emptyDir ist das geöffnete Verzeichnis von emptyFS.
type emptyDir struct {
	experimentalsys.UnimplementedFile
}

func (emptyDir) IsDir() (bool, experimentalsys.Errno)                          { return true, 0 }
func (emptyDir) Stat() (sys.Stat_t, experimentalsys.Errno)                     { return emptyDirStat, 0 }
func (emptyDir) Readdir(int) ([]experimentalsys.Dirent, experimentalsys.Errno) { return nil, 0 }

func isKeyboard(path string) bool {
	return strings.TrimPrefix(path, "/") == keyboardName
}

func (k *keyboardFS) OpenFile(path string, flag experimentalsys.Oflag, perm fs.FileMode) (experimentalsys.File, experimentalsys.Errno) {
	if !isKeyboard(path) {
		return k.FS.OpenFile(path, flag, perm)
	}
	if flag&(experimentalsys.O_WRONLY|experimentalsys.O_RDWR) != 0 || flag&experimentalsys.O_DIRECTORY != 0 {
		return nil, experimentalsys.EACCES
	}
	return &keyboardHandle{file: k.file}, 0
}

func (k *keyboardFS) Stat(path string) (sys.Stat_t, experimentalsys.Errno) {
	if isKeyboard(path) {
		return keyboardStat, 0
	}
	return k.FS.Stat(path)
}

func (k *keyboardFS) Lstat(path string) (sys.Stat_t, experimentalsys.Errno) {
	if isKeyboard(path) {
		return keyboardStat, 0
	}
	return k.FS.Lstat(path)
}

var keyboardStat = sys.Stat_t{Mode: fs.ModeDevice | fs.ModeCharDevice | 0o444, Nlink: 1}

// keyboardFile ist die eine Tastatur hinter allen geöffneten Handles.
type keyboardFile struct {
	mu sync.Mutex
	kb Keyboard
}

// keyboardHandle ist ein geöffnetes Handle der Tastatur; nicht blockierend
// liefert Read ohne Tastendruck EAGAIN (KeyPressed der Unit Crt).
type keyboardHandle struct {
	experimentalsys.UnimplementedFile
	file     *keyboardFile
	nonblock bool
}

func (h *keyboardHandle) Stat() (sys.Stat_t, experimentalsys.Errno) { return keyboardStat, 0 }
func (h *keyboardHandle) IsNonblock() bool                          { return h.nonblock }

func (h *keyboardHandle) SetNonblock(enable bool) experimentalsys.Errno {
	h.nonblock = enable
	return 0
}

// Poll meldet ohne Warten, ob eine Taste bereitsteht (POLLIN); eine Frist
// beachtet die Tastatur nicht.
func (h *keyboardHandle) Poll(flag experimentalsys.Pflag, _ int32) (bool, experimentalsys.Errno) {
	if flag != experimentalsys.POLLIN {
		return false, experimentalsys.ENOTSUP
	}
	f := h.file
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.kb.Ready(), 0
}

func (h *keyboardHandle) Read(buf []byte) (int, experimentalsys.Errno) {
	if len(buf) == 0 {
		return 0, 0
	}
	f := h.file
	f.mu.Lock()
	defer f.mu.Unlock()
	if h.nonblock && !f.kb.Ready() {
		return 0, experimentalsys.EAGAIN
	}
	n, err := f.kb.Read(buf)
	if n > 0 || err == nil || errors.Is(err, io.EOF) {
		return n, 0
	}
	return 0, experimentalsys.EIO
}

// rootWithKeyboard liefert das Dateisystem der Wurzel "/" mit der Tastatur;
// host ist das Hostverzeichnis der Wurzel ("" ohne Dateizugriff).
func rootWithKeyboard(host string, kb Keyboard) experimentalsys.FS {
	var base experimentalsys.FS
	if host != "" {
		base = sysfs.DirFS(host)
	}
	return newKeyboardFS(base, kb)
}
