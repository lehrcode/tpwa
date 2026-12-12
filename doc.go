// Package tpwa ist die Wurzel von Turbo Pascal WebAssembly (TPWA), einem Compiler für
// Turbo Pascal 7.0 nach WebAssembly (wasip1) und Windows (win32 und win64).
//
// Die öffentliche API liegt in den Paketen compiler und runner, die CLI in
// cmd/pascal. Das Wurzelpaket selbst enthält nur den Test-Harness, der alle
// Programme unter testdata/ übersetzt, ausführt und mit den erwarteten
// Ausgaben vergleicht.
package tpwa
