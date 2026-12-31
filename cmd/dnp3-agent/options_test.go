package main

import (
	"flag"
	"io"
	"strings"
	"testing"
)

func testOptions() (*flag.FlagSet, map[string]*string) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	values := map[string]*string{}
	for _, name := range oldOptions {
		values[name] = fs.String(name, "", "Usage of "+name)
	}
	return fs, values
}

func TestOldOptionNamesStillWork(t *testing.T) {
	for old, name := range oldOptions {
		for _, arg := range []string{"-" + old, "--" + old, "--" + name} {
			fs, values := testOptions()
			var log strings.Builder
			if err := parseOptions(fs, []string{arg, "x"}, &log); err != nil {
				t.Fatalf("%s: %v", arg, err)
			}
			if *values[name] != "x" {
				t.Errorf("%s: --%s = %q, want x", arg, name, *values[name])
			}
			if notice := strings.Contains(log.String(), "is now --"+name); notice != strings.HasSuffix(arg, old) {
				t.Errorf("%s: unexpected log %q", arg, log.String())
			}
		}
	}
}

func TestOldBoolOptionTakesNoValue(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	check := fs.Bool("check-config", false, "")
	for _, name := range oldOptions {
		if name != "check-config" {
			fs.String(name, "", "")
		}
	}
	if err := parseOptions(fs, []string{"-checkConfig", "-configPath", "x"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !*check || fs.Lookup("config").Value.String() != "x" {
		t.Errorf("check-config=%v config=%q", *check, fs.Lookup("config").Value)
	}
}

func TestUsageHidesOldNames(t *testing.T) {
	fs, _ := testOptions()
	var out strings.Builder
	fs.SetOutput(&out)
	_ = parseOptions(fs, []string{"-h"}, io.Discard)
	for old, name := range oldOptions {
		if !strings.Contains(out.String(), "--"+name) || strings.Contains(out.String(), old) {
			t.Errorf("usage should show --%s and hide %s:\n%s", name, old, out.String())
		}
	}
}
