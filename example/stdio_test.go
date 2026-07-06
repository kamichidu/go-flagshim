package example_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/kamichidu/go-flagshim"
)

// -----------------------------------------------------------------------------
// Example 1: Stdout from Context
// -----------------------------------------------------------------------------

type StdoutCommand struct{}

func (c *StdoutCommand) Name() string { return "stdout-cmd" }

func (c *StdoutCommand) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	return ctx
}

func (c *StdoutCommand) Run(ctx context.Context, args []string) error {
	// Retrieve standard output from context and write to it.
	stdout := flagshim.MustStdoutFromContext(ctx)
	fmt.Fprintln(stdout, "hello from stdout")
	return nil
}

func Example_stdout() {
	cmd := &StdoutCommand{}
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := flagshim.Run(
		context.Background(),
		strings.NewReader(""),
		&stdout,
		&stderr,
		cmd,
		[]string{"myapp"},
	)

	// Print the buffer contents to stdout so the Go Example engine captures it.
	fmt.Print(stdout.String())
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// hello from stdout
	// exit code: 0
}

// -----------------------------------------------------------------------------
// Example 2: Stderr from Context
// -----------------------------------------------------------------------------

type StderrCommand struct{}

func (c *StderrCommand) Name() string { return "stderr-cmd" }

func (c *StderrCommand) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	return ctx
}

func (c *StderrCommand) Run(ctx context.Context, args []string) error {
	// Retrieve standard error from context and write diagnostic logs.
	stderr := flagshim.MustStderrFromContext(ctx)
	fmt.Fprintln(stderr, "warning: something minor happened")
	return nil
}

func Example_stderr() {
	cmd := &StderrCommand{}
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := flagshim.Run(
		context.Background(),
		strings.NewReader(""),
		&stdout,
		&stderr,
		cmd,
		[]string{"myapp"},
	)

	// Print the buffer contents to stdout so the Go Example engine captures it.
	fmt.Print(stderr.String())
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// warning: something minor happened
	// exit code: 0
}

// -----------------------------------------------------------------------------
// Example 3: Stdin from Context
// -----------------------------------------------------------------------------

type StdinCommand struct{}

func (c *StdinCommand) Name() string { return "stdin-cmd" }

func (c *StdinCommand) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	return ctx
}

func (c *StdinCommand) Run(ctx context.Context, args []string) error {
	// Retrieve standard input from context and read from it.
	stdin := flagshim.MustStdinFromContext(ctx)
	data, err := io.ReadAll(stdin)
	if err != nil {
		return err
	}

	stdout := flagshim.MustStdoutFromContext(ctx)
	fmt.Fprintf(stdout, "read data: %s\n", string(data))
	return nil
}

func Example_stdin() {
	cmd := &StdinCommand{}
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	// Provide input using strings.NewReader
	code := flagshim.Run(
		context.Background(),
		strings.NewReader("interactive-user-input"),
		&stdout,
		&stderr,
		cmd,
		[]string{"myapp"},
	)

	fmt.Print(stdout.String())
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// read data: interactive-user-input
	// exit code: 0
}
