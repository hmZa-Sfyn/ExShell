// Package monkey provides a wrapper for executing Monkey language commands.
// It's the bridge between our Go shell and the Monkey interpreter.
// This is where we tame the monkey.
package monkey

import (
	"os/exec"
)

// Execute runs a given string of Monkey code.
// It calls the `monkey` command-line tool with the '-e' flag.
// This is a simple and robust way to get things done.
// Note: This assumes the 'monkey' interpreter is in the system's PATH.
// A truly sexy shell might bundle the interpreter or have a better way to find it.
func Execute(code string) (string, error) {
	// We use exec.Command to run the monkey interpreter.
	// The '-e' flag tells it to execute the provided string.
	cmd := exec.Command("monkey", "-e", code)

	// We capture the combined output (stdout and stderr) to be as informative as possible.
	// Being clear about errors is part of being sexy.
	output, err := cmd.CombinedOutput()
	if err != nil {
		// If the command fails, the output will contain the error message from the interpreter.
		// We return it so the shell can display it gracefully.
		return string(output), err
	}

	// If everything went well, we return the output.
	return string(output), nil
}
