# flagshim

[![Go Reference](https://pkg.go.dev/badge/github.com/kamichidu/go-flagshim.svg)](https://pkg.go.dev/github.com/kamichidu/go-flagshim)
[![CI](https://github.com/kamichidu/go-flagshim/actions/workflows/ci.yml/badge.svg)](https://github.com/kamichidu/go-flagshim/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/kamichidu/go-flagshim)](https://goreportcard.com/report/github.com/kamichidu/go-flagshim)
[![Release](https://img.shields.io/github/v/release/kamichidu/go-flagshim)](https://github.com/kamichidu/go-flagshim/releases)
[![License](https://img.shields.io/github/license/kamichidu/go-flagshim)](LICENSE)

A thin compatibility layer over Go's standard `flag` package.

> Command path constructs context.
>
> FlagSet defines parse boundaries.
>
> Leaf commands consume accumulated state.

---

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/kamichidu/go-flagshim"
)

func main() {
	root := &RootCommand{}

	os.Exit(flagshim.Run(
		context.Background(),
		os.Stdin,
		os.Stdout,
		os.Stderr,
		root,
		os.Args,
	))
}
```

A command only needs to register flags and implement its behavior.

```go
type HelloCommand struct {
	name string
}

func (c *HelloCommand) Name() string {
	return "hello"
}

func (c *HelloCommand) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	fs.StringVar(&c.name, "name", "world", "target name")
	fs.Alias("name", "n")
	return ctx
}

func (c *HelloCommand) Run(ctx context.Context, args []string) error {
	out := flagshim.MustStdoutFromContext(ctx)
	fmt.Fprintf(out, "Hello, %s!\n", c.name)
	return nil
}
```

This is intentionally close to the standard `flag` package.

`flagshim` extends the workflow around `flag.FlagSet` rather than replacing it.

---

## Features

- Thin compatibility layer over Go's standard `flag`
- Standard `flag.FlagSet` programming model
- Recursive subcommands
- Short and long option aliases (`-c`, `--config`)
- Context-based flag accumulation
- Explicit `stdin`, `stdout`, and `stderr`
- External Usage support
- Exit code mapping

---

## Philosophy

Go's standard `flag` package already provides a solid programming model.

The problem is usually not missing functionality, but repeated operational boilerplate.

Every CLI tends to implement the same patterns:

- command dispatch
- recursive `FlagSet`
- short option aliases
- help handling
- usage formatting
- global flag propagation

Frameworks such as Cobra or urfave/cli solve these problems by introducing their own programming models.

`flagshim` takes a different approach.

It preserves the standard `flag.FlagSet` mental model while standardizing the conventions repeatedly implemented around it.

The goal is not to build another CLI framework.

The goal is to make the standard library pleasant to use for larger command trees.

> flagshim standardizes conventions,
> not programming models.

---

## Examples

See the `example/` directory.

- Basic command
- Recursive subcommands
- Context-based flag accumulation
- stdin / stdout / stderr
- Usage customization
- Error handling
- Hooks
- Compatibility with the standard `flag` API

All examples are executable Go example tests.

---

## Design

### Command Path

Each command owns its own `FlagSet`.

Commands are traversed recursively until a leaf command is selected.

```text
root
`-- project
    `-- create
```

The command path defines the context available to the leaf command.

---

### Context Accumulation

Each command contributes its own state.

```text
RegisterFlags
      |
      v
Parse
      |
      v
Context
      |
      v
Run
```

Parent state remains available to child commands.

---

### Process Streams

`Run` receives process streams explicitly.

```go
flagshim.Run(
	ctx,
	os.Stdin,
	os.Stdout,
	os.Stderr,
	root,
	os.Args,
)
```

Commands retrieve only the streams they need.

```go
stdout := flagshim.MustStdoutFromContext(ctx)
stderr := flagshim.MustStderrFromContext(ctx)
stdin := flagshim.MustStdinFromContext(ctx)
```

---

### Error Handling

Commands return ordinary Go errors.

Applications decide how errors map to exit codes.

```text
Command
   |
   | error
   v
Run
   |
   v
ErrorMapper
   |
   v
process exit code
```

---

## Comparison

| Feature | flag | flagshim | Cobra / urfave |
| --- | --- | --- | --- |
| Standard `flag` API | yes | yes | no |
| Thin wrapper | yes | yes | no |
| Recursive subcommands | manual | yes | yes |
| Short option aliases | no | yes | yes |
| Context accumulation | no | yes | varies |
| Reflection | no | no | optional |
| New DSL | no | no | yes |

`flagshim` extends the standard programming model.

It does not replace it.

---

## Non-goals

`flagshim` intentionally does **not** provide:

- Reflection
- Struct tags
- Code generation
- Configuration loading
- Dependency injection
- Interactive prompts
- Replacement of standard `flag` semantics

If a feature requires a new DSL or replaces the standard `flag` mental model, it belongs outside `flagshim`.

---

## License

MIT
