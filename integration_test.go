package flagshim_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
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

	if appConf.Verbose {
		fmt.Fprintln(flagshim.Stdout, "[VERBOSE] Starting creation...")
	}
	fmt.Fprintf(flagshim.Stdout, "Created resource %q in project %q\n", c.name, projConf.ProjectID)
	return nil
}

func TestIntegration_Success(t *testing.T) {
	var outBuf bytes.Buffer
	var errBuf bytes.Buffer

	oldStdout := flagshim.Stdout
	oldStderr := flagshim.Stderr
	flagshim.Stdout = &outBuf
	flagshim.Stderr = &errBuf
	defer func() {
		flagshim.Stdout = oldStdout
		flagshim.Stderr = oldStderr
	}()

	root := &RootApp{}
	args := []string{"-v", "project", "-p", "my-project", "create", "-n", "my-bucket"}
	code := flagshim.Run(context.Background(), root, args)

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

	oldStdout := flagshim.Stdout
	oldStderr := flagshim.Stderr
	flagshim.Stdout = &outBuf
	flagshim.Stderr = &errBuf
	defer func() {
		flagshim.Stdout = oldStdout
		flagshim.Stderr = oldStderr
	}()

	root := &RootApp{}
	args := []string{"project", "-p", "my-project", "create"}
	code := flagshim.Run(context.Background(), root, args)

	if code != 1 {
		t.Errorf("expected exit code 1, got %d", code)
	}

	if !strings.Contains(errBuf.String(), "Error: --name is required") {
		t.Errorf("expected stderr to contain error about name, got: %s", errBuf.String())
	}
}
