// Package main is the entry point for ExShell.
// It initializes the shell and starts the main loop.
// This is where the magic begins!
package main

import (
	"fmt"
	"exshell/internal/shell"
)

func main() {
	fmt.Println("Starting ExShell... a shell so sexy it hurts.")
	// Initialize and run the core shell loop.
	// This will handle user input, command execution, and being awesome.
	shell.Run()
}
