## sc task context

Show or switch the taskwarrior context

### Synopsis

Show the active taskwarrior context and switch to another one.

Without arguments, a picker lists the contexts defined in .taskrc with
their read and write filters, the active one pre-selected. Pick "(none)"
to clear the context. With a name, that context is activated directly;
"none" clears it. With --show, only the active context is printed.

Keep in mind that the write filter of the active context is added to
every new task, e.g. by 'sc task add'.

```
sc task context [name|none] [flags]
```

### Options

```
  -h, --help[=true|false]   help for context
  -s, --show[=true|false]   Only print the active context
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
