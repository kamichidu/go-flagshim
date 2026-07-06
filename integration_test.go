package flagshim_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/kamichidu/go-flagshim"
)

type AppConfig struct {
	Verbose bool
}

type ProjectConfig struct {
	ProjectID string
}

type RootApp struct{}

func (c *RootApp) Name() string { return "gcloud-shim" }

func (c *RootApp) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	cfg := &AppConfig{}
	fs.BoolVar(&cfg.Verbose, "verbose", false, "enable verbose logging")
	fs.Alias("verbose", "v")
	return flagshim.ContextWithFlag(ctx, cfg)
}

func (c *RootApp) Run(ctx context.Context, args []string) error {
	return errors.New("gcloud-shim requires a subcommand")
}

func (c *RootApp) Commands() []flagshim.Command {
	return []flagshim.Command{&ProjectApp{}}
}

type ProjectApp struct{}

func (c *ProjectApp) Name() string { return "project" }

func (c *ProjectApp) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	cfg := &ProjectConfig{}
	fs.StringVar(&cfg.ProjectID, "project-id", "", "Google Cloud project ID")
	fs.Alias("project-id", "p")
	return flagshim.ContextWithFlag(ctx, cfg)
}

func (c *ProjectApp) Run(ctx context.Context, args []string) error {
	return errors.New("project requires a subcommand")
}

func (c *ProjectApp) Commands() []flagshim.Command {
	return []flagshim.Command{&CreateApp{}}
}

type CreateApp struct {
	name string
}

func (c *CreateApp) Name() string { return "create" }

func (c *CreateApp) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	fs.StringVar(&c.name, "name", "", "resource name to create")
	fs.Alias("name", "n")
	return ctx
}

func (c *CreateApp) Run(ctx context.Context, args []string) error {
	appConf := flagshim.MustFlagFromContext[AppConfig](ctx)
	projConf := flagshim.MustFlagFromContext[ProjectConfig](ctx)

	if projConf.ProjectID == "" {
		return errors.New("--project-id is required")
	}
	if c.name == "" {
		return errors.New("--name is required")
	}

	// Retrieve the explicit stdout writer from the standard context stream helpers!
	w := flagshim.MustStdoutFromContext(ctx)
	if appConf.Verbose {
		mustFprintln(w, "[VERBOSE] Starting creation...")
	}
	mustFprintf(w, "Created resource %q in project %q\n", c.name, projConf.ProjectID)
	return nil
}

func TestIntegration_Success(t *testing.T) {
	var outBuf bytes.Buffer
	var errBuf bytes.Buffer

	root := &RootApp{}
	argv := []string{"gcloud-shim", "-v", "project", "-p", "my-project", "create", "-n", "my-bucket"}

	// Pass outBuf directly to flagshim.Run.
	// flagshim.Run automatically registers the streams in context before traversal.
	code := flagshim.Run(context.Background(), strings.NewReader(""), &outBuf, &errBuf, root, argv)

	if code != 0 {
		t.Errorf("expected exit code 0, got %d. stderr: %s", code, errBuf.String())
	}

	expectedOut := "[VERBOSE] Starting creation...\nCreated resource \"my-bucket\" in project \"my-project\"\n"
	if outBuf.String() != expectedOut {
		t.Errorf("expected output %q, got %q", expectedOut, outBuf.String())
	}
}

func TestIntegration_ValidationError(t *testing.T) {
	var outBuf bytes.Buffer
	var errBuf bytes.Buffer

	root := &RootApp{}
	argv := []string{"gcloud-shim", "project", "-p", "my-project", "create"}

	code := flagshim.Run(context.Background(), strings.NewReader(""), &outBuf, &errBuf, root, argv)

	if code != 1 {
		t.Errorf("expected exit code 1, got %d", code)
	}

	if !strings.Contains(errBuf.String(), "Error: --name is required") {
		t.Errorf("expected stderr to contain error about name, got: %s", errBuf.String())
	}
}

func mustFprintf(w io.Writer, format string, args ...any) {
	if _, err := fmt.Fprintf(w, format, args...); err != nil {
		panic(err)
	}
}

func mustFprintln(w io.Writer, a ...any) {
	if _, err := fmt.Fprintln(w, a...); err != nil {
		panic(err)
	}
}

type commandFunc func(context.Context, []string) error

func (f commandFunc) Name() string { return "myapp" }
func (f commandFunc) RegisterFlags(ctx context.Context, fs *flagshim.FlagSet) context.Context {
	return ctx
}
func (f commandFunc) Run(ctx context.Context, args []string) error { return f(ctx, args) }

func TestFunctionAdapter_Integration(t *testing.T) {
	type contextKey string
	const testKey contextKey = "test-key"

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	expectedErr := errors.New("custom business failure")

	fn := commandFunc(func(ctx context.Context, args []string) error {
		// Verify standard stream helpers work inside the function
		stdoutWriter := flagshim.MustStdoutFromContext(ctx)
		mustFprintf(stdoutWriter, "args: %v", args)

		// Verify the function receives execution context (e.g. we can check a value)
		if ctx.Value(testKey) != "test-value" {
			return errors.New("missing context value")
		}

		return expectedErr
	})

	ctx := context.WithValue(context.Background(), testKey, "test-value")
	argv := []string{"myapp", "foo", "bar"}

	// Pass commandFunc directly to Run
	code := flagshim.Run(ctx, strings.NewReader(""), &stdout, &stderr, fn, argv)

	// Verify returned errors follow normal Run error mapping (errors mapped to 1)
	if code != 1 {
		t.Errorf("expected exit code 1, got %d", code)
	}

	if stdout.String() != "args: [foo bar]" {
		t.Errorf("expected stdout %q, got %q", "args: [foo bar]", stdout.String())
	}

	if !strings.Contains(stderr.String(), "Error: custom business failure") {
		t.Errorf("expected stderr to contain custom business failure, got %q", stderr.String())
	}
}
