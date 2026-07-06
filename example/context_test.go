package example_test

import (
	"context"
	"fmt"
	"os"

	"github.com/kamichidu/go-flagshim"
)

// -----------------------------------------------------------------------------
// Example 1: Type-Addressed Context Accumulation (Normal Case)
// -----------------------------------------------------------------------------

type GlobalFlags struct {
	Verbose bool
}

type ChildFlags struct {
	Force bool
}

type RootWithCtx struct{}

func (c *RootWithCtx) Name() string { return "root" }

func (c *RootWithCtx) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	cfg := &GlobalFlags{}
	fs.BoolVar(&cfg.Verbose, "verbose", false, "verbose output")
	fs.Alias("verbose", "v")
	// Use ContextWithFlag for type-addressed storage. No raw keys needed!
	return flagshim.ContextWithFlag(ctx, cfg)
}

func (c *RootWithCtx) Run(ctx context.Context, args []string) error {
	return nil
}

func (c *RootWithCtx) Commands() []flagshim.Command {
	return []flagshim.Command{&ChildWithCtx{}}
}

type ChildWithCtx struct{}

func (c *ChildWithCtx) Name() string { return "child" }

func (c *ChildWithCtx) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	cfg := &ChildFlags{}
	fs.BoolVar(&cfg.Force, "force", false, "force action")
	fs.Alias("force", "f")
	// Use ContextWithFlag for type-addressed storage.
	return flagshim.ContextWithFlag(ctx, cfg)
}

func (c *ChildWithCtx) Run(ctx context.Context, args []string) error {
	// Retrieve using type-based helpers. Highly readable and safe!
	globalFlags := flagshim.MustFlagFromContext[GlobalFlags](ctx)
	childFlags := flagshim.MustFlagFromContext[ChildFlags](ctx)

	fmt.Printf("global verbose: %t\n", globalFlags.Verbose)
	fmt.Printf("child force: %t\n", childFlags.Force)
	return nil
}

func Example_recursiveContextAccumulation() {
	root := &RootWithCtx{}
	code := flagshim.Run(context.Background(), os.Stdin, os.Stdout, os.Stdout, root, []string{"root", "-v", "child", "-f"})
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// global verbose: true
	// child force: true
	// exit code: 0
}

// -----------------------------------------------------------------------------
// Example 2: Keyed Context Escape Hatch (Duplicate Types Case)
// -----------------------------------------------------------------------------

type CopyFlags struct {
	Path string
}

type copyFlagKey string

const (
	sourceKey copyFlagKey = "source"
	targetKey copyFlagKey = "target"
)

type CopyCommand struct{}

func (c *CopyCommand) Name() string { return "copy" }

func (c *CopyCommand) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	sourceFlags := &CopyFlags{}
	fs.StringVar(&sourceFlags.Path, "source", "", "source path")
	fs.Alias("source", "s")

	targetFlags := &CopyFlags{}
	fs.StringVar(&targetFlags.Path, "target", "", "target path")
	fs.Alias("target", "t")

	// Same type CopyFlags is registered twice on the same path, so we use unique keys as an escape hatch.
	ctx = flagshim.ContextWithFlagKey(ctx, sourceKey, sourceFlags)
	ctx = flagshim.ContextWithFlagKey(ctx, targetKey, targetFlags)
	return ctx
}

func (c *CopyCommand) Run(ctx context.Context, args []string) error {
	// Retrieve using the custom keys
	source := flagshim.MustFlagFromContextKey[CopyFlags](ctx, sourceKey)
	target := flagshim.MustFlagFromContextKey[CopyFlags](ctx, targetKey)

	fmt.Printf("source: %s\n", source.Path)
	fmt.Printf("target: %s\n", target.Path)
	return nil
}

func Example_keyedContextEscapeHatch() {
	cmd := &CopyCommand{}
	code := flagshim.Run(context.Background(), os.Stdin, os.Stdout, os.Stdout, cmd, []string{"copy", "-s", "src.txt", "-t", "dst.txt"})
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// source: src.txt
	// target: dst.txt
	// exit code: 0
}
