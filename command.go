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

// ParentCommand represents a command that has subcommands.
type ParentCommand interface {
	Command

	Commands() []Command
}
