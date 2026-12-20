// Package rtl enthält die Laufzeitbibliothek von TPWA als Pascal-Quelltext
// (system.pas, später crt.pas und dos.pas). Der Compiler übersetzt sie wie
// normale Units mit.
package rtl

import "embed"

// FS enthält die Pascal-Quelltexte der Laufzeit-Units, z. B. "system.pas";
// unter windows/ die Units, die es nur auf Windows-Zielen gibt (Etappe 28:
// windows.pas, Etappe 36: auch für win64, Etappe 61: commdlg.pas).
//
//go:embed *.pas *.inc windows/*.pas windows/*.inc linux/*.inc
var FS embed.FS
