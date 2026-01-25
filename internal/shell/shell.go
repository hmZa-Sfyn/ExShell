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

const commandPlaceholder = "{users_commands!}"

// Run starts the main shell loop.
// It uses a powerful readline library and a stateful, embedded Monkey interpreter.
func Run() {
	// --- Readline and History Setup ---
	configDir, err := config.GetConfigDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not create config directory: %v\n", err)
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

	// --- Stateful Interpreter and Startup Scripts ---
	executor := monkey.NewExecutor()
	commandTemplate := commandPlaceholder // Default template

	if configDir != "" {
		// 1. Run the one-time startup script (`init.monkey`)
		initScriptPath := filepath.Join(configDir, "init.monkey")
		if _, err := os.Stat(initScriptPath); err == nil {
			content, readErr := os.ReadFile(initScriptPath)
			if readErr != nil {
				fmt.Fprintf(os.Stderr, "Error reading startup script %s: %v\n", initScriptPath, readErr)
			} else {
				output, _ := executor.Execute(string(content))
				if output != "" {
					fmt.Println(output)
				}
			}
		}

		// 2. Load the command template file (`command_template.monkey`)
	templatePath := filepath.Join(configDir, "command_template.monkey")
		if _, err := os.Stat(templatePath); err == nil {
			content, readErr := os.ReadFile(templatePath)
			if readErr != nil {
				fmt.Fprintf(os.Stderr, "Error reading command template %s: %v\n", templatePath, readErr)
			} else {
				// Ensure the placeholder exists in the template
				if strings.Contains(string(content), commandPlaceholder) {
					commandTemplate = string(content)
					fmt.Println("Loaded command template.")
				} else {
					fmt.Fprintf(os.Stderr, "Warning: command template file does not contain `%s`. It will not be used.\n", commandPlaceholder)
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

		// Inject the user's command into the template
		finalCode := strings.Replace(commandTemplate, commandPlaceholder, line, 1)

		// Execute the final code using the PERSISTENT Monkey interpreter.
		output, execErr := executor.Execute(finalCode)
		if execErr != nil {
			fmt.Fprintf(os.Stderr, "[DEBUG] Go execution error: %v\n", execErr)
		}

		if output != "" {
			fmt.Println(output)
		}
	}

	fmt.Println("Goodbye, space cowboy...")
}