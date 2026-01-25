// Package errors defines custom error types for ExShell.
// Having well-defined errors makes the shell more robust and debuggable.
// This is how we handle problems with style.
package errors

import "fmt"

// CommandNotFoundError is returned when a command is not found.
// It's more specific than a generic error, which is cool.
type CommandNotFoundError struct {
	Command string
}

func (e *CommandNotFoundError) Error() string {
	return fmt.Sprintf("command not found: %s. But don't worry, we still love you.", e.Command)
}

// InvalidConfigError is for when the config file is messed up.
// We can give the user helpful advice instead of just crashing.
type InvalidConfigError struct {
	Path string
	Err  error
}

func (e *InvalidConfigError) Error() string {
	return fmt.Sprintf("your config at %s is having a bad day: %v. Maybe offer it some coffee?", e.Path, e.Err)
}
