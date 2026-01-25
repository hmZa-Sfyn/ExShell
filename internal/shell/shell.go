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
// It uses a powerful readline library to provide history and editing capabilities.
// So cool. So sexy.
func Run() {
	// Get the config directory for storing history.
	// This makes our shell play nice with the user's system.
	configDir, err := config.GetConfigDir()
	if err != nil {
		// Not a fatal error, we can still run without history persistence.
		fmt.Fprintf(os.Stderr, "Warning: could not create config directory for history: %v\n", err)
	}
	historyFile := ""
	if configDir != "" {
		historyFile = filepath.Join(configDir, "history")
	}

	// Configure our sexy readline instance.
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "🐒> ",
		HistoryFile:     historyFile,
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
		// Auto-completion feature could be added here later for extra sexiness.
		HistorySearchFold: true,
	})
	if err != nil {
		// If readline fails, we can't really run a cool shell.
		panic(err)
	}
	defer rl.Close() // Clean up on exit.

	fmt.Println("Welcome to ExShell. The shell that's cooler than a polar bear's toenails.")
	fmt.Println("Use arrow keys to navigate history. Press Ctrl+D or type 'exit' to quit.")

	for {
		// Read a line of input from the user.
		line, err := rl.Readline()

		if err == readline.ErrInterrupt {
			// User pressed Ctrl+C. In a real shell, this might cancel a running command.
			// For now, we just give them a new prompt.
			continue
		} else if err == io.EOF {
			// User pressed Ctrl+D, which means they want to exit.
			break
		}

		// Trim whitespace and check for the exit command.
		line = strings.TrimSpace(line)
		if line == "exit" {
			break
		}
		
		if line == "" {
		    continue
		}

		// Execute the command using our Monkey interpreter wrapper.
		output, err := monkey.Execute(line)

		// The output from monkey.Execute contains both stdout and stderr from the interpreter.
		// It's important to show this to the user, regardless of the error status.
		if output != "" {
			fmt.Println(output)
		}

		if err != nil {
			// The 'err' here is from Go's 'os/exec' package if the command fails to run.
			// The actual Monkey language error is in the 'output' above.
			// We can log this for debugging if needed, but it's not usually user-facing.
			// fmt.Fprintf(os.Stderr, "[DEBUG] Go execution error: %v\n", err)
		}
	}
	fmt.Println("Goodbye, space cowboy...")
}