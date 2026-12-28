package flagshim

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

type helpTestCommand struct {
	name          string
	children      []Command
	custom        bool
	commandsCalls int
	runCalls      int
}

func (c *helpTestCommand) Name() string { return c.name }
func (c *helpTestCommand) RegisterFlags(ctx context.Context, fs *FlagSet) context.Context {
	if c.custom {
		fs.Usage = func() { writeDiagnostic(fs.Output(), "custom usage\n") }
	}
	return ctx
}
func (c *helpTestCommand) Run(context.Context, []string) error {
	c.runCalls++
	return nil
}
func (c *helpTestCommand) Commands() []Command {
	c.commandsCalls++
	return c.children
}

func TestParentWithoutSubcommandDoesNotListCommands(t *testing.T) {
	root := &helpTestCommand{name: "app", children: []Command{&helpTestCommand{name: "child"}}}
	code := Run(context.Background(), nil, &bytes.Buffer{}, &bytes.Buffer{}, root, []string{"app"})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if root.commandsCalls != 0 {
		t.Fatalf("Commands() calls = %d, want 0", root.commandsCalls)
	}
	if root.runCalls != 1 {
		t.Fatalf("Run() calls = %d, want 1", root.runCalls)
	}
}

func TestHelpListsDirectCommands(t *testing.T) {
	root := &helpTestCommand{name: "app", children: []Command{
		&helpTestCommand{name: "leaf"},
		&helpTestCommand{name: "other", children: []Command{&helpTestCommand{name: "nested"}}},
	}}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), nil, &stdout, &stderr, root, []string{"app", "--help"})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	want := "Usage of app:\nCommands:\n  leaf\n  other\n"
	if got := stdout.String(); got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestHelpListsCommandsAtActiveLevel(t *testing.T) {
	root := &helpTestCommand{name: "app", children: []Command{
		&helpTestCommand{name: "project", children: []Command{&helpTestCommand{name: "build"}}},
	}}
	var stdout bytes.Buffer
	code := Run(context.Background(), nil, &stdout, &bytes.Buffer{}, root, []string{"app", "project", "--help"})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	want := "Usage of project:\nCommands:\n  build\n"
	if got := stdout.String(); got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestHelpWithoutChildrenAndCustomUsage(t *testing.T) {
	t.Run("without children", func(t *testing.T) {
		root := &helpTestCommand{name: "app"}
		var stdout bytes.Buffer
		Run(context.Background(), nil, &stdout, &bytes.Buffer{}, root, []string{"app", "--help"})
		if strings.Contains(stdout.String(), "Commands:") {
			t.Fatalf("unexpected command section: %q", stdout.String())
		}
	})
	t.Run("custom usage", func(t *testing.T) {
		root := &helpTestCommand{name: "app", custom: true, children: []Command{&helpTestCommand{name: "child"}}}
		var stdout bytes.Buffer
		code := Run(context.Background(), nil, &stdout, &bytes.Buffer{}, root, []string{"app", "--help"})
		if code != 0 || stdout.String() != "custom usage\n" {
			t.Fatalf("code = %d, stdout = %q", code, stdout.String())
		}
	})
}
