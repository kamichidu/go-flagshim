package example_test

import (
	"context"
	"fmt"
	"os"

	"github.com/kamichidu/go-flagshim"
)

type MinimalCommand struct{}

func (c *MinimalCommand) Name() string { return "minimal" }

func (c *MinimalCommand) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	return ctx
}

func (c *MinimalCommand) Run(ctx context.Context, args []string) error {
	fmt.Printf("minimal executed with args: %v\n", args)
	return nil
}

func Example_minimal() {
	cmd := &MinimalCommand{}
	code := flagshim.Run(context.Background(), os.Stdin, os.Stdout, os.Stdout, cmd, []string{"myapp", "foo", "bar"})
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// minimal executed with args: [foo bar]
	// exit code: 0
}
