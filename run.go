package flagshim

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
)

// Run executes the command tree and returns a process exit code suitable for os.Exit.
//
// stdin, stdout, and stderr are explicit process streams. Run stores them in the
// context before command traversal so commands may retrieve them with
// MustStdinFromContext, MustStdoutFromContext, and MustStderrFromContext.
//
// argv must be the complete process argument vector, typically os.Args. The first
// element, argv[0], is treated as the program name and ignored automatically. If
// argv is nil or empty, Run behaves as if no command-line arguments were given.
//
// A typical main function is:
//
//	os.Exit(flagshim.Run(
//		context.Background(),
//		os.Stdin,
//		os.Stdout,
//		os.Stderr,
//		root,
//		os.Args,
//	))
func Run(
	ctx context.Context,
	stdin io.Reader,
	stdout io.Writer,
	stderr io.Writer,
	root Command,
	argv []string,
) int {
	// Inject process streams explicitly into context.
	ctx = ContextWithStdin(ctx, stdin)
	ctx = ContextWithStdout(ctx, stdout)
	ctx = ContextWithStderr(ctx, stderr)

	// argv represents the complete process argument vector. argv[0], when present,
	// is the executable path/name and is not passed to command traversal.
	var actualArgs []string
	if len(argv) > 1 {
		actualArgs = argv[1:]
	}

	path, activeFS, activeCtx, err := traverseAndParse(ctx, root, actualArgs)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			// Help requested! Print usage to stdout.
			if activeFS != nil {
				activeFS.SetOutput(stdout)
				activeFS.Usage()
			}
			return MapError(root, err)
		}

		// Parse error or strict subcommand error! Print error and usage to stderr.
		var parseErr *ParseError
		if errors.As(err, &parseErr) {
			writeDiagnostic(stderr, "Error: %v\n", parseErr.Err)
			if parseErr.FlagSet != nil {
				parseErr.FlagSet.SetOutput(stderr)
				parseErr.FlagSet.Usage()
			}
		} else {
			writeDiagnostic(stderr, "Error: %v\n", err)
		}
		return MapError(root, err)
	}

	// Execute PreHooks from root to leaf
	for _, cmd := range path {
		if pre, ok := cmd.(PreHook); ok {
			var hookErr error
			activeCtx, hookErr = pre.PreRun(activeCtx, activeFS.Args())
			if hookErr != nil {
				writeDiagnostic(stderr, "Error: %v\n", hookErr)
				return MapError(root, hookErr)
			}
		}
	}

	// Execute the Leaf command (which is the last one in the path)
	leafCmd := path[len(path)-1]
	err = leafCmd.Run(activeCtx, activeFS.Args())
	if err != nil {
		writeDiagnostic(stderr, "Error: %v\n", err)
		return MapError(root, err)
	}

	// Execute PostHooks from leaf to root
	for i := len(path) - 1; i >= 0; i-- {
		cmd := path[i]
		if post, ok := cmd.(PostHook); ok {
			postErr := post.PostRun(activeCtx, activeFS.Args())
			if postErr != nil {
				writeDiagnostic(stderr, "Error: %v\n", postErr)
				return MapError(root, postErr)
			}
		}
	}

	return 0
}

// traverseAndParse navigates the command tree recursively parsing flags at each step.
func traverseAndParse(ctx context.Context, cmd Command, args []string) ([]Command, *FlagSet, context.Context, error) {
	var path []Command
	currentCmd := cmd
	currentArgs := args
	var currentFS *FlagSet
	var currentCtx = ctx

	for {
		path = append(path, currentCmd)

		// Create a new FlagSet with ContinueOnError so we can intercept help/errors
		currentFS = NewFlagSet(currentCmd.Name(), flag.ContinueOnError)

		// Let the command register its flags and contribute to the context
		currentCtx = currentCmd.RegisterFlags(currentCtx, currentFS)

		// Silence standard flag package's internal error/usage output during Parse
		currentFS.SetOutput(io.Discard)

		// Parse arguments for this level
		err := currentFS.Parse(currentArgs)
		if err != nil {
			if errors.Is(err, flag.ErrHelp) {
				if parent, ok := currentCmd.(CommandWithChildren); ok {
					currentFS.commands = parent.Commands()
				}
			}
			return path, currentFS, currentCtx, &ParseError{Err: err, FlagSet: currentFS}
		}

		// Check if we should traverse to a subcommand
		parent, isParent := currentCmd.(CommandWithChildren)
		if !isParent {
			// Leaf command found
			break
		}

		remArgs := currentFS.Args()
		if len(remArgs) == 0 {
			// No subcommand name provided, so the parent command itself is the leaf
			break
		}
		children := parent.Commands()
		currentFS.commands = children

		subName := remArgs[0]
		var subCmd Command
		for _, sub := range children {
			if sub.Name() == subName {
				subCmd = sub
				break
			}
		}

		if subCmd == nil {
			// If a node owns subcommands, command selection is strict.
			// Any possible subcommand name that doesn't match a child is a usage/parse error.
			err := fmt.Errorf("unknown command %q", subName)
			return path, currentFS, currentCtx, &ParseError{Err: err, FlagSet: currentFS}
		}

		// Traverse deeper
		currentCmd = subCmd
		currentArgs = remArgs[1:]
	}

	return path, currentFS, currentCtx, nil
}
