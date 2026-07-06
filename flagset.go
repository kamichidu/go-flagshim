package flagshim

import (
	"flag"
	"fmt"
	"sort"
	"strings"
)

// FlagSet wraps standard *flag.FlagSet to support aliases and custom usage formatting.
type FlagSet struct {
	*flag.FlagSet
	aliases map[string]string   // alias -> primary
	primary map[string][]string // primary -> aliases
}

// NewFlagSet creates a new FlagSet with the given name and error handling.
func NewFlagSet(name string, errorHandling flag.ErrorHandling) *FlagSet {
	fs := &FlagSet{
		FlagSet: flag.NewFlagSet(name, errorHandling),
		aliases: make(map[string]string),
		primary: make(map[string][]string),
	}
	fs.initUsage()
	return fs
}

// Alias binds a new alias name to an existing flag in the FlagSet.
func (fs *FlagSet) Alias(name, alias string) {
	if fs.aliases == nil {
		fs.aliases = make(map[string]string)
		fs.primary = make(map[string][]string)
	}

	fl := fs.FlagSet.Lookup(name)
	if fl == nil {
		panic(fmt.Sprintf("flagshim: flag %q not found to create alias %q", name, alias))
	}

	// Bind the same underlying Value to the alias flag.
	fs.FlagSet.Var(fl.Value, alias, fl.Usage)

	fs.aliases[alias] = name
	fs.primary[name] = append(fs.primary[name], alias)
}

// PrintDefaults prints the default values of all defined command-line flags.
// It groups aliases together so that they are presented as a single logical option.
func (fs *FlagSet) PrintDefaults() {
	w := fs.Output()
	fs.FlagSet.VisitAll(func(f *flag.Flag) {
		// If it's an alias, skip printing it here because we print it alongside the primary flag.
		if _, isAlias := fs.aliases[f.Name]; isAlias {
			return
		}

		// Collect all names (primary followed by its aliases)
		var names []string
		names = append(names, f.Name)
		for _, alias := range fs.primary[f.Name] {
			names = append(names, alias)
		}

		// Sort names shortest-first so single-character short options appear before long options.
		sort.Slice(names, func(i, j int) bool {
			return len(names[i]) < len(names[j])
		})

		// Prefixes with double hyphens '--' for names of length > 1, and single hyphen '-' for length == 1.
		var formattedNames []string
		for _, name := range names {
			if len(name) > 1 {
				formattedNames = append(formattedNames, "--"+name)
			} else {
				formattedNames = append(formattedNames, "-"+name)
			}
		}
		prefix := "  " + strings.Join(formattedNames, ", ")

		name, usage := flag.UnquoteUsage(f)
		if len(name) > 0 {
			prefix += " " + name
		}

		var b strings.Builder
		b.WriteString(prefix)
		if len(b.String()) <= 4 {
			b.WriteByte('\t')
		} else {
			b.WriteString("\n    \t")
		}
		b.WriteString(strings.ReplaceAll(usage, "\n", "\n    \t"))

		if !isZeroValue(f) {
			if strings.Contains(fmt.Sprintf("%T", f.Value), "string") {
				b.WriteString(fmt.Sprintf(" (default %q)", f.DefValue))
			} else {
				b.WriteString(fmt.Sprintf(" (default %s)", f.DefValue))
			}
		}
		b.WriteByte('\n')
		fmt.Fprint(w, b.String())
	})
}

// initUsage sets the default Usage function on the underlying FlagSet.
func (fs *FlagSet) initUsage() {
	fs.FlagSet.Usage = func() {
		if fs.FlagSet.Name() == "" {
			fmt.Fprintf(fs.Output(), "Usage:\n")
		} else {
			fmt.Fprintf(fs.Output(), "Usage of %s:\n", fs.FlagSet.Name())
		}
		fs.PrintDefaults()
	}
}

// isZeroValue returns true if the flag value is the default zero value of its type.
func isZeroValue(f *flag.Flag) bool {
	t := fmt.Sprintf("%T", f.Value)
	val := f.DefValue
	switch {
	case strings.Contains(t, "bool"):
		return val == "false"
	case strings.Contains(t, "duration"):
		return val == "0s" || val == "0"
	case strings.Contains(t, "int") || strings.Contains(t, "uint") || strings.Contains(t, "float"):
		return val == "0"
	case strings.Contains(t, "string"):
		return val == "" || val == `""`
	}
	return val == ""
}
