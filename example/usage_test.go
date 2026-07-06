package example_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/kamichidu/go-flagshim"
)

type ConfigCommand struct {
	config string
}

func (c *ConfigCommand) Name() string { return "app" }

func (c *ConfigCommand) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	fs.StringVar(&c.config, "config", "default.json", "path to configuration `file`")
	fs.Alias("config", "c")
	return ctx
}

func (c *ConfigCommand) Run(ctx context.Context, args []string) error {
	return nil
}

func Example_help() {
	cmd := &ConfigCommand{}
	code := flagshim.Run(context.Background(), os.Stdin, os.Stdout, os.Stdout, cmd, []string{"myapp", "--help"})
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// Usage of app:
	//   -c, --config file
	//     	path to configuration file (default "default.json")
	// exit code: 0
}

func Example_parseErrors() {
	cmd := &ConfigCommand{}
	code := flagshim.Run(context.Background(), os.Stdin, os.Stdout, os.Stdout, cmd, []string{"myapp", "--unknown-flag"})
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// Error: flag provided but not defined: -unknown-flag
	// Usage of app:
	//   -c, --config file
	//     	path to configuration file (default "default.json")
	// exit code: 2
}

func Example_usagePrintOnce() {
	cmd := &ConfigCommand{}
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	// Case 1: Help output flow (-h / --help) -> goes strictly to stdout
	_ = flagshim.Run(
		context.Background(),
		strings.NewReader(""),
		&stdout,
		&stderr,
		cmd,
		[]string{"myapp", "--help"},
	)

	helpStdoutCount := strings.Count(stdout.String(), "Usage of app:")
	helpStderrCount := strings.Count(stderr.String(), "Usage of app:")
	fmt.Printf("help: stdout usage count = %d, stderr usage count = %d\n", helpStdoutCount, helpStderrCount)

	// Reset buffers
	stdout.Reset()
	stderr.Reset()

	// Case 2: Parse error flow -> goes strictly to stderr
	_ = flagshim.Run(
		context.Background(),
		strings.NewReader(""),
		&stdout,
		&stderr,
		cmd,
		[]string{"myapp", "--unknown-flag"},
	)

	errorStdoutCount := strings.Count(stdout.String(), "Usage of app:")
	errorStderrCount := strings.Count(stderr.String(), "Usage of app:")
	fmt.Printf("error: stdout usage count = %d, stderr usage count = %d\n", errorStdoutCount, errorStderrCount)

	// Output:
	// help: stdout usage count = 1, stderr usage count = 0
	// error: stdout usage count = 0, stderr usage count = 1
}
