// Package shell contains the core logic for the shell's REPL (Read-Eval-Print Loop).
// It's responsible for reading user input, sending it to the Monkey interpreter,
// and printing the output. It's the heart of ExShell.
package shell

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"exshell/internal/config"
	"exshell/internal/monkey"
	"github.com/chzyer/readline"
)

// Run starts the main shell loop.
// It uses a powerful readline library and a stateful, embedded Monkey interpreter.
func Run() {
	// --- Readline and History Setup ---
	configDir, err := config.GetConfigDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not create config directory for history: %v\n", err)
	}
	historyFile := ""
	if configDir != "" {
		historyFile = filepath.Join(configDir, "history")
	}

	rl, err := readline.NewEx(&readline.Config{
		Prompt:            "🐒> ",
		HistoryFile:       historyFile,
		InterruptPrompt:   "^C",
		EOFPrompt:         "exit",
		HistorySearchFold: true,
	})
	if err != nil {
		panic(err)
	}
	defer rl.Close()

	// --- Stateful Interpreter and Startup Script ---
	// Create a single, persistent Monkey environment for the entire session.
	executor := monkey.NewExecutor()

	// Look for and run the user's startup script.
	if configDir != "" {
		initScriptPath := filepath.Join(configDir, "init.monkey")
		if _, err := os.Stat(initScriptPath); err == nil {
			// The init.monkey file exists, so let's execute it.
			content, readErr := os.ReadFile(initScriptPath)
			if readErr != nil {
				fmt.Fprintf(os.Stderr, "Error reading startup script %s: %v\n", initScriptPath, readErr)
			} else {
				// Execute the script and print any output it generates (e.g., welcome messages).
				output, _ := executor.Execute(string(content))
				if output != "" {
					fmt.Println(output)
				}
			}
		}
	}

	fmt.Println("Welcome to ExShell. Use arrow keys for history. Type 'exit' to quit.")

	// --- Main REPL Loop ---
	for {
		line, err := rl.Readline()
		if err == readline.ErrInterrupt {
			continue
		} else if err == io.EOF {
			break
		}

		line = strings.TrimSpace(line)
		if line == "exit" {
			break
		}
		if line == "" {
			continue
		}

		// Execute the command using the PERSISTENT Monkey interpreter.
		output, err := executor.Execute(line)
		if err != nil {
			// This error is from our Go code, not the Monkey interpreter itself.
			// It's unlikely to happen but we log it just in case.
			fmt.Fprintf(os.Stderr, "[DEBUG] Go execution error: %v\n", err)
		}

		// The output from the interpreter contains both results and errors, so we always print it.
		if output != "" {
			fmt.Println(output)
		}
	}

	fmt.Println("Goodbye, space cowboy...")
}
