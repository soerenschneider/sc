package cmd

// taskContext.go adds `sc task context`: shows the active taskwarrior
// context and switches it, either via a picker or directly by name.

import (
	"errors"
	"fmt"

	"charm.land/huh/v2"
	"github.com/spf13/cobra"

	"github.com/soerenschneider/sc/internal/taskwarrior"
	"github.com/soerenschneider/sc/internal/tui"
)

var taskContextShow bool

var taskContextCmd = &cobra.Command{
	Use:   "context [name|none]",
	Short: "Show or switch the taskwarrior context",
	Long: `Show the active taskwarrior context and switch to another one.

Without arguments, a picker lists the contexts defined in .taskrc with
their read and write filters, the active one pre-selected. Pick "(none)"
to clear the context. With a name, that context is activated directly;
"none" clears it. With --show, only the active context is printed.

Keep in mind that the write filter of the active context is added to
every new task, e.g. by 'sc task add'.`,
	Args:              cobra.MaximumNArgs(1),
	ValidArgsFunction: completeTaskContexts,
	RunE:              runTaskContext,
}

func init() {
	taskContextCmd.Flags().BoolVarP(&taskContextShow, "show", "s", false, "Only print the active context")
	taskCmd.AddCommand(taskContextCmd)
}

func runTaskContext(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()

	contexts, current, err := taskwarrior.Contexts(ctx)
	if err != nil {
		return fmt.Errorf("fetching taskwarrior contexts: %w", err)
	}

	if taskContextShow {
		fmt.Println(describeContext(contexts, current))
		return nil
	}

	var target string
	if len(args) == 1 {
		target = args[0]
		if target == "none" {
			target = ""
		} else if _, found := taskwarrior.FindContext(contexts, target); !found {
			return fmt.Errorf("unknown context %q", target)
		}
	} else {
		if len(contexts) == 0 {
			fmt.Println("No contexts defined, see 'task help context'.")
			return nil
		}
		var ok bool
		target, ok, err = pickContext(contexts, current)
		if err != nil || !ok {
			return err
		}
	}

	if target == current {
		fmt.Println(describeContext(contexts, current) + " (unchanged)")
		return nil
	}
	if err := taskwarrior.SetContext(ctx, target); err != nil {
		return fmt.Errorf("switching taskwarrior context: %w", err)
	}
	fmt.Println(describeContext(contexts, target))
	return nil
}

// pickContext lets the user choose a context, "" being none. ok is false if
// the user aborted.
func pickContext(contexts []taskwarrior.Context, current string) (string, bool, error) {
	options := []huh.Option[string]{huh.NewOption("(none)", "")}
	for _, c := range contexts {
		label := c.Name + "  " + tui.DimStyle.Render(contextFilters(c))
		options = append(options, huh.NewOption(label, c.Name))
	}

	selected := current
	err := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Context").
				Description("Active: " + contextName(current) + " · ↑↓ navigate · enter picks").
				Options(options...).
				Value(&selected),
		).Title("🧭  Taskwarrior context"),
	).WithTheme(huh.ThemeFunc(taskAddTheme)).Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return "", false, nil
		}
		return "", false, err
	}
	return selected, true, nil
}

// describeContext renders the context called name with its filters.
func describeContext(contexts []taskwarrior.Context, name string) string {
	c, found := taskwarrior.FindContext(contexts, name)
	if !found {
		return "context: " + contextName(name)
	}
	return fmt.Sprintf("context: %s (%s)", c.Name, contextFilters(c))
}

func contextFilters(c taskwarrior.Context) string {
	return fmt.Sprintf("read: %s · write: %s", orDash(c.Read), orDash(c.Write))
}

func contextName(name string) string {
	if name == "" {
		return "(none)"
	}
	return name
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func completeTaskContexts(cmd *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	contexts, _, err := taskwarrior.Contexts(cmd.Context())
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	names := []string{"none"}
	for _, c := range contexts {
		names = append(names, c.Name)
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}
