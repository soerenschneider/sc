## sc task add

Interactively create a taskwarrior task

### Synopsis

Interactive alternative to 'task add' with picker-driven project,
tag, and attribute selection.

Loads the taxonomy of known projects and tag categories from a YAML file
(default: ~/.sc/taskwarrior.yaml, override with --config). When the file
is absent, a small generic GTD taxonomy is used.

The Project step is a filterable picker with the configured
'default_project' pre-selected (falls back to "inbox" when the projects
list contains it). Press "/" to filter, esc/enter to exit filter mode,
↑↓ to navigate, enter to pick. To create a new project (or subproject
like "myproject.sub"), pick "＋ create new…" at the bottom of the list
and type the full dotted name in the follow-up input.

An optional Depends-on step lists pending tasks; "(none)" is the default,
so enter skips it. Pick a task to append depends:<ID> to the invocation.

The project and tags are pre-selected based on the description, marked
with ✨ and the reason. They are deduced from, in this order:
  - rules in the taxonomy YAML, mapping keywords to a project and/or tags.
    A rule applies if any of its keywords is found; a single word also
    matches longer words starting with it ("zahnarzt" → "Zahnarzttermin"):
      suggestions:
        - keywords: [zahnarzt, dentist]
          project: health
          tags: ["@phone"]
        - keywords: ["tax return", steuer]
          project: finance
  - a description word matching the last part of a project name,
    e.g. "openbao" → homelab.openbao
  - the projects and tags of existing tasks with similar descriptions
Tags the context's write filter adds, other location tags if it adds one,
and projects outside the one it sets are not suggested.

If a taskwarrior context is active, the first step asks which context to
add the task under, the active one pre-selected along with what its write
filter adds to the task, e.g. +@work. The choice applies to this task only
(via rc.context); switch the active context with 'sc task context'.

```
sc task add [flags]
```

### Options

```
  -c, --config string       Path to taxonomy YAML (default ~/.sc/taskwarrior.yaml; falls back to generic GTD)
  -h, --help[=true|false]   help for add
```

### Options inherited from parent commands

```
      --no-telemetry[=true|false]   Do not perform check for updated version
      --profile string              Profile to use
      --quiet[=true|false]          Only print errors
  -v, --verbose[=true|false]        Print debug logs
```

### SEE ALSO

* [sc task](sc_task.md)	 - Taskwarrior helpers
