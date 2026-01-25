// Package monkey provides a stateful wrapper for the embedded Monkey interpreter.
// It holds the execution environment, allowing variables and functions to persist
// throughout the shell's lifecycle.
package monkey

import (
	"bytes"
	"fmt"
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

// NewExecutor creates a new, stateful Monkey interpreter environment
// and loads it with both standard and custom built-in functions.
func NewExecutor() *Executor {
	env := object.NewEnvironment()

	// Manually add our own user-friendly `println` function.
	env.Set("println", &object.Builtin{
		Fn: func(args ...object.Object) object.Object {
			var parts []interface{}
			for _, arg := range args {
				parts = append(parts, arg.Inspect())
			}
			// We use Go's fmt.Println, which handles spacing and newlines automatically.
			// This is redirected to our output buffer during execution.
			fmt.Println(parts...)
			return nil
		},
	})

	return &Executor{
		env: env,
	}
}

// Execute runs a string of Monkey code within the persistent environment.
// It captures and returns any output or errors from the interpreter, and it
// also prints the result of the last evaluated expression, just like a REPL.
func (e *Executor) Execute(code string) (string, error) {
	// To capture all output, we redirect `os.Stdout` to an in-memory pipe.
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	l := lexer.New(code)
	p := parser.New(l)
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		// If there are parsing errors, print them to the output pipe.
		for _, msg := range p.Errors() {
			io.WriteString(w, "ParserError: "+msg+"\n")
		}
	} else {
		// If parsing is successful, evaluate the code.
		// NOTE: The skx/monkey Eval function automatically finds built-ins like `puts`.
		// It also finds the ones we added manually to the environment, like `println`.
		evaluated := evaluator.Eval(program, e.env)

		// After evaluation, check if there's a result to display.
		if evaluated != nil && evaluated.Type() != object.NULL_OBJ {
			// Write the string representation of the result to our output pipe.
			io.WriteString(w, evaluated.Inspect())
			io.WriteString(w, "\n")
		}
	}

	// Restore the original stdout and read everything that was written to our pipe.
	w.Close()
	os.Stdout = oldStdout
	var buf bytes.Buffer
	io.Copy(&buf, r)

	// Return the captured output, trimming any trailing newline for clean display.
	return strings.TrimRight(buf.String(), "\n"), nil
}