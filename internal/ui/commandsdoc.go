package ui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jaforsgren/LGTMFaster/internal/ui/components"
)

// commandsDocViews names the views in the order docs/commands-and-keys.md lists their keys.
var commandsDocViews = []struct {
	state ViewState
	name  string
}{
	{ViewDashboard, components.ViewNameDashboard},
	{ViewNews, components.ViewNameNews},
	{ViewPRList, components.ViewNamePRList},
	{ViewPRInspect, components.ViewNamePRInspect},
	{ViewPipelineList, components.ViewNamePipelines},
	{ViewPipelineRuns, components.ViewNamePipelineRuns},
	{ViewPipelineRun, components.ViewNamePipelineRun},
	{ViewPipelineLog, components.ViewNamePipelineLog},
	{ViewAccounts, components.ViewNameAccounts},
}

const commandsDocHeader = `# Commands and keys

<!-- Generated from the command registry (internal/ui/commands.go); do not edit.
     Regenerate with: go test ./internal/ui -run TestCommandsDoc -update -->

The same key means the same thing in LGTMFaster, cmdban and postOffice. ` + "`ctrl+c`" + ` quits from
anywhere; ` + "`q`" + ` goes back and quits only from the top. Text boxes take ` + "`ctrl+g`" + ` to edit in ` + "`$EDITOR`" + `.
See [the guide](guide.md) for what each view shows.
`

// CommandsDoc is docs/commands-and-keys.md: every command, then every view's keys, as registered.
func (cr *CommandRegistry) CommandsDoc() string {
	var b strings.Builder
	b.WriteString(commandsDocHeader)
	b.WriteString("\n## Commands\n\n| Command | Aliases | |\n|---|---|---|\n")
	for _, command := range cr.uniqueCommands() {
		aliases := make([]string, len(command.Aliases))
		for i, alias := range command.Aliases {
			aliases[i] = "`:" + alias + "`"
		}
		fmt.Fprintf(&b, "| `:%s` | %s | %s |\n", command.Name, strings.Join(aliases, ", "), command.Description)
	}

	b.WriteString("\n## Keys\n")
	for _, view := range commandsDocViews {
		fmt.Fprintf(&b, "\n### %s\n\n| Key | |\n|---|---|\n", view.name)
		for _, navigation := range []bool{false, true} {
			for _, kb := range cr.visibleBindings(view.state, navigation, func(*KeyBinding) bool { return true }) {
				fmt.Fprintf(&b, "| `%s` | %s |\n", kb.ShortHelp, kb.Description)
			}
		}
	}
	return b.String()
}

// uniqueCommands lists every command once (the map also holds them under their aliases), by name.
func (cr *CommandRegistry) uniqueCommands() []*Command {
	var commands []*Command
	for name, command := range cr.commands {
		if name == command.Name {
			commands = append(commands, command)
		}
	}
	slices.SortFunc(commands, func(a, b *Command) int { return strings.Compare(a.Name, b.Name) })
	return commands
}
