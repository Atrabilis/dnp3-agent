package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

// version is set at build time by the release pipeline with
// -ldflags "-X main.version=<tag or git describe>". Nobody edits it by hand: when it
// is not set, the commit that Go embeds in every build from a git checkout is
// used instead.
var version = "dev"

type buildVCS struct {
	revision string
	time     string
	modified bool
}

func readBuildVCS() buildVCS {
	var v buildVCS
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return v
	}
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			v.revision = s.Value
		case "vcs.time":
			v.time = s.Value
		case "vcs.modified":
			v.modified = s.Value == "true"
		}
	}
	return v
}

// agentVersion is the version printed by -version and logged when listening.
// It always identifies the commit:
//   - built with the git describe output, e.g. "v1.1.0-0-gdef1234",
//     or "v1.1.0-0-gdef1234-dirty" with uncommitted changes;
//   - built with plain `go build`: "dev+<commit>" (".dirty" when modified), or
//     "dev+unknown" outside a git checkout.
func agentVersion() string {
	return formatVersion(version, readBuildVCS())
}

func formatVersion(label string, vcs buildVCS) string {
	label = strings.TrimPrefix(strings.TrimSpace(label), "dnp3-agent/")
	if label == "" {
		label = "dev"
	}
	short := vcs.revision
	if len(short) > 12 {
		short = short[:12]
	}
	if label == "dev" {
		if short == "" {
			return "dev+unknown"
		}
		label += "+" + short
	} else if short != "" && !strings.Contains(label, short[:7]) {
		// A label that does not name the commit (a bare tag) gets it appended.
		label += "+" + short
	}
	if vcs.modified && !strings.HasSuffix(label, "dirty") {
		label += ".dirty"
	}
	return label
}

func printVersion() {
	vcs := readBuildVCS()
	fmt.Printf("dnp3-agent %s\n", agentVersion())
	if vcs.revision != "" {
		fmt.Printf("commit %s (%s)\n", vcs.revision, vcs.time)
	}
	fmt.Printf("go %s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
}
