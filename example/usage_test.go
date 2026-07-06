package example_test

import (
	"context"
	"fmt"
	"os"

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
	oldStdout := flagshim.Stdout
	flagshim.Stdout = os.Stdout
	defer func() { flagshim.Stdout = oldStdout }()

	code := flagshim.Run(context.Background(), cmd, []string{"--help"})
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// Usage of app:
	//   -config, -c file
	//     	path to configuration file (default "default.json")
	// exit code: 0
}

func Example_parseErrors() {
	cmd := &ConfigCommand{}
	oldStderr := flagshim.Stderr
	flagshim.Stderr = os.Stdout
	defer func() { flagshim.Stderr = oldStderr }()

	code := flagshim.Run(context.Background(), cmd, []string{"--unknown-flag"})
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// Error: flag provided but not defined: -unknown-flag
	// Usage of app:
	//   -config, -c file
	//     	path to configuration file (default "default.json")
	// exit code: 2
}
