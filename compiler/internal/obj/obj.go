// Package obj ist das neutrale Objektmodell zwischen Codegenerator und
// Dateiformat (Etappe 23): Abschnitte mit Inhalt, Relocations und
// Importen. Das Paket pe schreibt daraus eine .exe, das Paket elf ein
// Linux-Programm (Etappe 55).
package obj

// Section ist ein Abschnitt des Programms. Hinter Data folgen BSS
// Null-Bytes, die nicht in der Datei stehen.
type Section struct {
	Name   string
	Data   []byte
	BSS    int64
	Exec   bool // Code
	Write  bool // beschreibbar
	Relocs []Reloc
}

// Size ist die Größe im Speicher.
func (s *Section) Size() int64 { return int64(len(s.Data)) + s.BSS }

// RelocKind unterscheidet Relocations.
type RelocKind uint8

// Arten von Relocations.
const (
	Abs32 RelocKind = iota // absolute 32-Bit-Adresse des Ziels plus der Wert an der Stelle
	Rel32                  // Ziel - (Adresse der Stelle + 4) plus der Wert an der Stelle
	Abs64                  // absolute 64-Bit-Adresse des Ziels plus der Wert an der Stelle (win64)
	RVA32                  // 32-Bit-RVA (Ziel - ImageBase) plus der Wert an der Stelle (z. B. .pdata)
)

// Ref ist ein Ziel: eine Stelle in einem Abschnitt oder der Eintrag eines
// Imports in der Importadressentabelle.
type Ref struct {
	Sec    *Section
	Off    int64
	Import *Import
}

// Reloc ist eine Stelle mit vier Adressbytes in einem Abschnitt.
type Reloc struct {
	Off    int64
	Kind   RelocKind
	Target Ref
}

// Import ist eine Funktion aus einer dynamischen Bibliothek (Name oder,
// wenn Ordinal > 0, Import über Ordinalnummer).
type Import struct {
	DLL, Name string
	Ordinal   uint16
}

// Symbol ist eine benannte Routine im Code (für die Symboltabelle von ELF,
// Etappe 55): Abschnitt, Versatz und Länge.
type Symbol struct {
	Name      string
	Sec       *Section
	Off, Size int64
}

// File ist das ganze Programm. Die Reihenfolge der Abschnitte ist die im
// Speicher; Entry ist der Einsprungpunkt. Symbols sind die Routinen mit
// Namen (nur ELF schreibt sie).
type File struct {
	Sections []*Section
	Imports  []*Import
	Entry    Ref
	Symbols  []Symbol
}

// Import liefert den Import dll!name und legt ihn beim ersten Mal an.
func (f *File) Import(dll, name string) *Import {
	for _, im := range f.Imports {
		if im.DLL == dll && im.Name == name {
			return im
		}
	}
	im := &Import{DLL: dll, Name: name}
	f.Imports = append(f.Imports, im)
	return im
}
