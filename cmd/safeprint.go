package main

import (
	"fmt"
	"io"
	"os"

	"continuum/internal/termsafe"
)

// Text read from Continuum storage (snapshots, handoffs, artifacts, search
// hits) can come from other agents or machines through a shared remote. These
// helpers strip terminal control sequences before it reaches the terminal.

func writeSafe(w io.Writer, s string) {
	_, _ = io.WriteString(w, termsafe.Clean(s))
}

// printSafe is fmt.Print for storage-derived text.
func printSafe(s string) { writeSafe(os.Stdout, s) }

// printlnSafe is fmt.Println for storage-derived text.
func printlnSafe(s string) { writeSafe(os.Stdout, s+"\n") }

// printfSafe is fmt.Printf for storage-derived text; the formatted result is cleaned.
func printfSafe(format string, args ...any) { writeSafe(os.Stdout, fmt.Sprintf(format, args...)) }
