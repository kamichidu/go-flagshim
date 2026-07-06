package example_test

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/kamichidu/go-flagshim"
)

var ErrUnauthorized = errors.New("unauthorized action")

type AppWithExitPolicy struct{}

func (c *AppWithExitPolicy) Name() string { return "myapp" }

func (c *AppWithExitPolicy) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	return ctx
}

func (c *AppWithExitPolicy) Run(ctx context.Context, args []string) error {
	return ErrUnauthorized
}

// MapError is implemented by the root command to centralize exit-code policies.
func (c *AppWithExitPolicy) MapError(err error) int {
	if errors.Is(err, ErrUnauthorized) {
		return 401
	}
	return 1
}

func Example_errorMapping() {
	cmd := &AppWithExitPolicy{}
	oldStderr := flagshim.Stderr
	flagshim.Stderr = os.Stdout
	defer func() { flagshim.Stderr = oldStderr }()

	code := flagshim.Run(context.Background(), cmd, nil)
	fmt.Printf("exit code: %d\n", code)

	// Output:
	// Error: unauthorized action
	// exit code: 401
}
