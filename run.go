package flagshim

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

var (
	// Stdout is the writer used for stdout printing (e.g. Help usage).
	Stdout io.Writer = os.Stdout

	// Stderr is the writer used for stderr printing (e.g. Parse errors).
	Stderr io.Writer = os.Stderr
)

// Run parses arguments and traverses the command tree, executing the selected command leaf.
// It returns an exit code suitable for os.Exit.
func Run(ctx context.Context, root Command, args []string) int {
	path, activeFS, activeCtx, err := traverseAndParse(ctx, root, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			// Help requested! Print usage to Stdout.
			if activeFS != nil {
				activeFS.SetOutput(Stdout)
				activeFS.Usage()
			}
			return MapError(root, err)
		}

		// Parse error! Print error and usage to Stderr.
		var parseErr *ParseError
		if errors.As(err, &parseErr) {
			fmt.Fprintf(Stderr, "Error: %v\n", parseErr.Err)
			if parseErr.FlagSet != nil {
				parseErr.FlagSet.SetOutput(Stderr)
				parseErr.FlagSet.Usage()
			}
		} else {
			fmt.Fprintf(Stderr, "Error: %v\n", err)
		}
		return MapError(root, err)
	}

	// Execute PreHooks from root to leaf
	for _, cmd := range path {
		if pre, ok := cmd.(PreHook); ok {
			var hookErr error
			activeCtx, hookErr = pre.PreRun(activeCtx, activeFS.Args())
			if hookErr != nil {
				fmt.Fprintf(Stderr, "Error: %v\n", hookErr)
				return MapError(root, hookErr)
			}
		}
	}

	// Execute the Leaf command (which is the last one in the path)
	leafCmd := path[len(path)-1]
	err = leafCmd.Run(activeCtx, activeFS.Args())
	if err != nil {
		fmt.Fprintf(Stderr, "Error: %v\n", err)
		return MapError(root, err)
	}

	// Execute PostHooks from leaf to root
	for i := len(path) - 1; i >= 0; i-- {
		cmd := path[i]
		if post, ok := cmd.(PostHook); ok {
			postErr := post.PostRun(activeCtx, activeFS.Args())
			if postErr != nil {
				fmt.Fprintf(Stderr, "Error: %v\n", postErr)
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

		// Parse arguments for this level
		err := currentFS.Parse(currentArgs)
		if err != nil {
			return path, currentFS, currentCtx, &ParseError{Err: err, FlagSet: currentFS}
		}

		// Check if we should traverse to a subcommand
		parent, isParent := currentCmd.(ParentCommand)
		if !isParent {
			// Leaf command found
			break
		}

		remArgs := currentFS.Args()
		if len(remArgs) == 0 {
			// No subcommand name provided, so the parent command itself is the leaf
			break
		}

		subName := remArgs[0]
		var subCmd Command
		for _, sub := range parent.Commands() {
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
