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
	code := flagshim.Run(context.Background(), os.Stdin, os.Stdout, os.Stdout, root, []string{"myapp", "child", "foo", "bar"})
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// child executed with args: [foo bar]
	// exit code: 0
}

func Example_unknownSubcommand() {
	root := &RootCmd{}

	// Calling an unknown subcommand "typo" on a command implementing CommandWithChildren
	code := flagshim.Run(context.Background(), os.Stdin, os.Stdout, os.Stdout, root, []string{"myapp", "typo"})
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// Error: unknown command "typo"
	// Usage of app:
	// Commands:
	//   child
	// exit code: 2
}

// commandFunc adapts a plain function to the Command interface.
type commandFunc func(context.Context, []string) error

func (f commandFunc) Name() string { return "myapp" }
func (f commandFunc) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	return ctx
}
func (f commandFunc) Run(ctx context.Context, args []string) error { return f(ctx, args) }

func Example_commandFunc() {
	// A simple commandFunc that executes directly as the root command.
	cmd := commandFunc(func(ctx context.Context, args []string) error {
		stdout := flagshim.MustStdoutFromContext(ctx)
		fmt.Fprintf(stdout, "executing lightweight command with args: %v\n", args)
		return nil
	})

	// Pass the function adapter directly to flagshim.Run.
	code := flagshim.Run(
		context.Background(),
		os.Stdin,
		os.Stdout,
		os.Stdout,
		cmd,
		[]string{"myapp", "arg1", "arg2"},
	)
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// executing lightweight command with args: [arg1 arg2]
	// exit code: 0
}
