// Package rtl enthält die Laufzeitbibliothek von TPWA als Pascal-Quelltext
// (system.pas, später crt.pas und dos.pas). Der Compiler übersetzt sie wie
// normale Units mit.
package rtl

import "embed"

// FS enthält die Pascal-Quelltexte der Laufzeit-Units, z. B. "system.pas";
// unter win32/ die Units, die es nur beim Ziel win32 gibt (Etappe 28:
// windows.pas).
//
//go:embed *.pas *.inc win32/*.pas win32/*.inc
var FS embed.FS
