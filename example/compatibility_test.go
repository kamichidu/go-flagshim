package example_test

import (
	"context"
	"fmt"
	"os"

	"github.com/kamichidu/go-flagshim"
)

type StandardCompatCommand struct {
	config  string
	verbose bool
	port    int
}

func (c *StandardCompatCommand) Name() string { return "compat" }

func (c *StandardCompatCommand) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	// 1. StringVar, BoolVar, and IntVar behave exactly like Go's standard flag package.
	fs.StringVar(&c.config, "config", "default.json", "path to configuration file")
	fs.BoolVar(&c.verbose, "verbose", false, "verbose output")
	fs.IntVar(&c.port, "port", 8080, "port number")

	// 2. The embedded *flag.FlagSet remains accessible whenever standard flag features are directly needed.
	_ = fs.FlagSet.Lookup("config")

	return ctx
}

func (c *StandardCompatCommand) Run(ctx context.Context, args []string) error {
	fmt.Printf("config: %s, verbose: %t, port: %d\n", c.config, c.verbose, c.port)
	return nil
}

func Example_compatibility() {
	cmd := &StandardCompatCommand{}

	// 3. flagshim's FlagSet.Parse accepts standard flag syntax (both -- and -).
	argv := []string{"compat", "--config", "prod.json", "-verbose", "--port", "9090"}
	code := flagshim.Run(context.Background(), os.Stdin, os.Stdout, os.Stdout, cmd, argv)
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// config: prod.json, verbose: true, port: 9090
	// exit code: 0
}
