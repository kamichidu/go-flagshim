package example_test

import (
	"context"
	"fmt"
	"os"

	"github.com/kamichidu/go-flagshim"
)

type RootCmd struct{}

func (c *RootCmd) Name() string { return "app" }
func (c *RootCmd) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	return ctx
}
func (c *RootCmd) Run(ctx context.Context, args []string) error {
	return nil
}
func (c *RootCmd) Commands() []flagshim.Command {
	return []flagshim.Command{&ChildCmd{}}
}

type ChildCmd struct{}

func (c *ChildCmd) Name() string { return "child" }
func (c *ChildCmd) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	return ctx
}
func (c *ChildCmd) Run(ctx context.Context, args []string) error {
	fmt.Printf("child executed with args: %v\n", args)
	return nil
}

func Example_nestedCommands() {
	root := &RootCmd{}
	code := flagshim.Run(context.Background(), root, []string{"child", "foo", "bar"})
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// child executed with args: [foo bar]
	// exit code: 0
}

func Example_unknownSubcommand() {
	root := &RootCmd{}
	oldStderr := flagshim.Stderr
	flagshim.Stderr = os.Stdout
	defer func() { flagshim.Stderr = oldStderr }()

	// Calling an unknown subcommand "typo" on a ParentCommand "app"
	code := flagshim.Run(context.Background(), root, []string{"typo"})
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// Error: unknown command "typo"
	// Usage of app:
	// exit code: 2
}
