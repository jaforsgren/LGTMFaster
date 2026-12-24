package main

import (
	"fmt"

	"github.com/jaforsgren/LGTMFaster/internal/cli"
	"github.com/jaforsgren/LGTMFaster/internal/headless"
	"github.com/jaforsgren/LGTMFaster/internal/listing"
	"github.com/jaforsgren/LGTMFaster/internal/usage"
	"github.com/jaforsgren/LGTMFaster/internal/version"
)

const programName = "lgtmfaster"

var (
	optionLog     = usage.Option{Name: "log", Value: "file", Help: "also write the session log to file (it is always in :logs)"}
	optionVersion = usage.Option{Name: "version", Help: "print the version and exit"}
	// The flag package handles -h and --help itself; the option is only listed.
	optionHelp = usage.Option{Name: "h", Long: "help", Help: "show this help"}
)

func versionLine() string {
	return fmt.Sprintf("%s %s (commit %s, built %s)", programName, version.Version, version.GitCommit, version.BuildDate)
}

func helpPage() usage.Page {
	return usage.Page{
		Summary: programName + " " + version.Version + " - review pull requests and pipelines from GitHub and Azure DevOps",
		Usages: []string{
			programName + " [-log <file>]",
			programName + " -prs | -pl",
			programName + " -pr [pull request options]",
			programName + " " + linkCommand + " [folder]",
			programName + " -login github|azure [-clientId <id>] [-tenant <tenant>]",
		},
		Sections: []usage.Section{
			{Title: "Options:", Options: []usage.Option{optionLog, optionVersion, optionHelp}},
			{Title: "Listing options (print and exit):", Options: listing.Options()},
			{Title: "Pull request options (from the branch checked out here, pushed to origin):", Options: headless.Options()},
			{Title: "Sign-in options (or add an account in the TUI with :accounts, then a):", Options: cli.Options()},
		},
		Examples: []usage.Example{
			{Command: programName, Help: "open the dashboard"},
			{Command: programName + " -prs", Help: "print your open pull requests"},
			{Command: programName + " -pl | grep failed", Help: "find pipelines whose latest run failed"},
			{Command: programName + " -pr", Help: "create a PR from the current branch into " + headless.DefaultTargetBranch},
			{Command: programName + " -pr -t develop -a 1234", Help: "into develop, linked to work item 1234"},
			{Command: programName + " -pr -de", Help: "write the description in $EDITOR first"},
			{Command: programName + ` -pr -i -a "1234,5678"`, Help: "open the TUI's new PR form, prefilled"},
			{Command: programName + " " + linkCommand, Help: "link this clone to its origin repository, for checking out its PRs (g)"},
			{Command: programName + " -login azure", Help: "sign in to Azure DevOps with the browser and pick the organizations"},
		},
	}
}
