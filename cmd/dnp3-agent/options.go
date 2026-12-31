package main

import (
	"flag"
	"fmt"
	"io"
)

// oldOptions maps the option names of earlier releases to the current ones.
// They keep working, with a notice, so that installed services do not break.
var oldOptions = map[string]string{
	"checkConfig": "check-config",
	"configPath":  "config",
	"envPath":     "env-file",
	"metricsFile": "metrics-file",
}

// parseOptions parses args, accepting the old option names too. Notices go to log.
func parseOptions(fs *flag.FlagSet, args []string, log io.Writer) error {
	for old, name := range oldOptions {
		// Both names share the value, so it does not matter which one is used.
		fs.Var(fs.Lookup(name).Value, old, "Old name of --"+name)
	}
	fs.Usage = func() { printOptions(fs) }
	if err := fs.Parse(args); err != nil {
		return err
	}
	fs.Visit(func(f *flag.Flag) {
		if name, old := oldOptions[f.Name]; old {
			_, _ = fmt.Fprintf(log, "dnp3-agent: option -%s is now --%s; the old name still works\n", f.Name, name)
		}
	})
	return nil
}

// printOptions lists the current options, without the old names.
func printOptions(fs *flag.FlagSet) {
	out := fs.Output()
	_, _ = fmt.Fprintln(out, "Usage: dnp3-agent [options]")
	fs.VisitAll(func(f *flag.Flag) {
		if _, old := oldOptions[f.Name]; old {
			return
		}
		value, usage := flag.UnquoteUsage(f)
		if value != "" {
			value = " " + value
		}
		if f.DefValue != "" && f.DefValue != "false" {
			usage += " (default " + f.DefValue + ")"
		}
		_, _ = fmt.Fprintf(out, "  --%s%s\n    \t%s\n", f.Name, value, usage)
	})
}
