package taskwarrior

// context.go reads and switches taskwarrior contexts. A context is a named
// pair of filters: the read filter narrows reports, the write filter is
// appended to every `task add`, e.g. "+@work".

import (
	"context"
	"sort"
	"strings"
)

// noContext is the argument to `task context` that clears the context.
const noContext = "none"

// Context is a taskwarrior context as defined in .taskrc.
type Context struct {
	Name  string
	Read  string
	Write string
}

// Contexts returns the defined contexts sorted by name, and the name of the
// active one ("" if none is active).
func Contexts(ctx context.Context) ([]Context, string, error) {
	// `task _show` prints the whole effective configuration as key=value
	// lines, so a single call yields all contexts and the active one.
	out, err := output(ctx, "_show")
	if err != nil {
		return nil, "", err
	}
	contexts, current := parseContexts(splitLines(out))
	return contexts, current, nil
}

// parseContexts extracts the contexts and the active context from the
// key=value lines of `task _show`.
func parseContexts(lines []string) ([]Context, string) {
	var current string
	byName := map[string]*Context{}
	get := func(name string) *Context {
		if c, found := byName[name]; found {
			return c
		}
		c := &Context{Name: name}
		byName[name] = c
		return c
	}

	for _, line := range lines {
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		if key == "context" {
			current = value
			continue
		}
		rest, found := strings.CutPrefix(key, "context.")
		if !found {
			continue
		}
		// The name may contain dots itself, so cut from the right.
		i := strings.LastIndex(rest, ".")
		if i <= 0 {
			continue
		}
		switch name, kind := rest[:i], rest[i+1:]; kind {
		case "read":
			get(name).Read = value
		case "write":
			get(name).Write = value
		}
	}

	contexts := make([]Context, 0, len(byName))
	for _, c := range byName {
		contexts = append(contexts, *c)
	}
	sort.Slice(contexts, func(i, j int) bool { return contexts[i].Name < contexts[j].Name })

	if current == noContext {
		current = ""
	}
	return contexts, current
}

// SetContext activates the context name, or clears it if name is "".
func SetContext(ctx context.Context, name string) error {
	if name == "" {
		name = noContext
	}
	_, err := output(ctx, "rc.confirmation=off", "context", name)
	return err
}

// FindContext returns the context called name.
func FindContext(contexts []Context, name string) (Context, bool) {
	for _, c := range contexts {
		if c.Name == name {
			return c, true
		}
	}
	return Context{}, false
}
