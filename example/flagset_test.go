package example_test

import (
	"context"
	"fmt"

	"github.com/kamichidu/go-flagshim"
)

type AliasCommand struct {
	config string
}

func (c *AliasCommand) Name() string { return "alias" }

func (c *AliasCommand) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	fs.StringVar(&c.config, "config", "default.json", "path to configuration `file`")
	fs.Alias("config", "c")
	return ctx
}

func (c *AliasCommand) Run(ctx context.Context, args []string) error {
	fmt.Printf("config path: %s\n", c.config)
	return nil
}

func Example_alias() {
	// Running with the short alias flag -c
	cmd := &AliasCommand{}
	code := flagshim.Run(context.Background(), cmd, []string{"-c", "dev.json"})
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// config path: dev.json
	// exit code: 0
}
