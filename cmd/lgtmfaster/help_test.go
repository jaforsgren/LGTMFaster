package main

import (
	"flag"
	"strings"
	"testing"

	"github.com/jaforsgren/LGTMFaster/internal/usage"
	"github.com/jaforsgren/LGTMFaster/internal/version"
)

func TestHelpPage_ListsEveryRegisteredFlag(t *testing.T) {
	fs := flag.NewFlagSet(programName, flag.ContinueOnError)
	registerFlags(fs)
	var help strings.Builder
	usage.Write(&help, helpPage())

	fs.VisitAll(func(registered *flag.Flag) {
		if !strings.Contains(help.String(), "-"+registered.Name) {
			t.Errorf("-%s is registered but missing from the help", registered.Name)
		}
	})
}

func TestVersionLine_NamesTheBuild(t *testing.T) {
	line := versionLine()
	for _, want := range []string{programName, version.Version, version.GitCommit, version.BuildDate} {
		if !strings.Contains(line, want) {
			t.Errorf("version line %q lacks %q", line, want)
		}
	}
}
