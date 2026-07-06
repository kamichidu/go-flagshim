package flagshim

import (
	"context"
)

// Command represents a single command in the CLI.
type Command interface {
	Name() string

	RegisterFlags(
		ctx context.Context,
		fs *FlagSet,
	) context.Context

	Run(
		ctx context.Context,
		args []string,
	) error
}

// CommandWithChildren represents a command that optionally exposes child commands.
type CommandWithChildren interface {
	Command

	Commands() []Command
}
