package ui

import (
	"strings"

	"github.com/jaforsgren/LGTMFaster/internal/ui/views"
)

const commandPrefix = ":"

// dashboardMode is a view the dashboard's Modes pane lists: the keys that open it (from the PR
// list or the dashboard), and the command, whose aliases are read from the registry so the pane
// stays in step with it. args follows the command name, as the command expects them.
type dashboardMode struct {
	name    string
	keys    string
	command string
	args    string
}

var dashboardModes = []dashboardMode{
	{name: "Dashboard", keys: keyDashboard, command: "dashboard"},
	{name: "News", keys: keyNews, command: "news"},
	{name: "Pull requests", command: "pr"},
	{name: "Closed PRs", keys: keyClosedPRs, command: "closed"},
	{name: "New PR", keys: keyNewPRPrefix + keyNewPR, command: "pr", args: "<repo>:<branch>"},
	{name: "Pipelines", command: "pipelines"},
	{name: "Link repo", keys: keyLinkRepo, command: "link", args: "[path]"},
	{name: "Linked repos", command: "repos"},
	{name: "Accounts", command: "accounts"},
	{name: "Resume session", command: "session"},
	{name: "Logs", command: "logs"},
	{name: "Settings", command: "settings"},
}

// Modes lists dashboardModes with each command and its aliases, or the command with its arguments.
func (cr *CommandRegistry) Modes() []views.DashboardMode {
	modes := make([]views.DashboardMode, 0, len(dashboardModes))
	for _, mode := range dashboardModes {
		command, ok := cr.commands[mode.command]
		if !ok {
			continue
		}
		modes = append(modes, views.DashboardMode{Name: mode.name, Keys: mode.keys, Commands: modeCommands(command, mode.args)})
	}
	return modes
}

func modeCommands(command *Command, args string) string {
	if args != "" {
		return commandPrefix + command.Name + " " + args
	}
	names := append([]string{command.Name}, command.Aliases...)
	return commandPrefix + strings.Join(names, " "+commandPrefix)
}
