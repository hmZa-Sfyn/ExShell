// Package monkey provides a stateful wrapper for the embedded Monkey interpreter.
// It holds the execution environment, allowing variables and functions to persist
// throughout the shell's lifecycle.
package monkey

import (
	"bytes"
	"io"
	"os"
	"strings"

	"github.com/skx/monkey/evaluator"
	"github.com/skx/monkey/lexer"
	"github.com/skx/monkey/object"
	"github.com/skx/monkey/parser"
)

// Executor holds the persistent environment for the Monkey interpreter.
// This is the magic that lets us remember variables and functions.
type Executor struct {
	env *object.Environment
}

// NewExecutor creates a new, stateful Monkey interpreter environment.
func NewExecutor() *Executor {
	return &Executor{
		env: object.NewEnvironment(),
	}
}

// Execute runs a string of Monkey code within the persistent environment.
// It captures and returns any output or errors from the interpreter.
func (e *Executor) Execute(code string) (string, error) {
	// To capture the output of functions like `puts` and `println`, which write
	// to standard output, we temporarily redirect the `os.Stdout` stream to an
	// in-memory pipe.
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Create a new lexer and parser for the input code.
	l := lexer.New(code)
	p := parser.New(l)
	program := p.ParseProgram()

	// CRUCIALLY: we evaluate the parsed program in the *same* persistent
	// environment (`e.env`) every time. This is what preserves state.
	evaluator.Eval(program, e.env)

	// Restore the original stdout and read whatever was written to our pipe.
	w.Close()
	os.Stdout = oldStdout
	var buf bytes.Buffer
	io.Copy(&buf, r)

	// The `skx/monkey` Eval function prints parser and runtime errors to stdout,
	// so the output buffer will contain either the program's result or any errors.
	// We trim the trailing newline for cleaner display in the shell.
	return strings.TrimRight(buf.String(), "\n"), nil
}