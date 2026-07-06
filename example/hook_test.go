package example_test

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/kamichidu/go-flagshim"
)

type HookedCommand struct{}

func (c *HookedCommand) Name() string { return "hooked" }
func (c *HookedCommand) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	return ctx
}
func (c *HookedCommand) Run(ctx context.Context, args []string) error {
	fmt.Println("run executed")
	return nil
}

func (c *HookedCommand) PreRun(ctx context.Context, args []string) (context.Context, error) {
	fmt.Println("pre-run executed")
	return ctx, nil
}

func (c *HookedCommand) PostRun(ctx context.Context, args []string) error {
	fmt.Println("post-run executed")
	return nil
}

func Example_hooks() {
	cmd := &HookedCommand{}
	code := flagshim.Run(context.Background(), cmd, nil)
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// pre-run executed
	// run executed
	// post-run executed
	// exit code: 0
}

type FailingPreHookCommand struct{}

func (c *FailingPreHookCommand) Name() string { return "failing-pre" }
func (c *FailingPreHookCommand) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	return ctx
}
func (c *FailingPreHookCommand) Run(ctx context.Context, args []string) error {
	fmt.Println("run executed (should not happen!)")
	return nil
}
func (c *FailingPreHookCommand) PreRun(ctx context.Context, args []string) (context.Context, error) {
	fmt.Println("pre-run failing")
	return ctx, errors.New("pre-run error")
}

func Example_hooksFailing() {
	cmd := &FailingPreHookCommand{}
	oldStderr := flagshim.Stderr
	flagshim.Stderr = os.Stdout
	defer func() { flagshim.Stderr = oldStderr }()

	code := flagshim.Run(context.Background(), cmd, nil)
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// pre-run failing
	// Error: pre-run error
	// exit code: 1
}
