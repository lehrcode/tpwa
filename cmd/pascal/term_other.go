//go:build !unix && !windows

package main

import "os"

// openTerminal: ohne Terminal-Unterstützung ist stdin immer ein Strom.
func openTerminal(*os.File) terminal { return nil }

func fileReady(*os.File) bool { return true }
