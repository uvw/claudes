package cli

import "github.com/spf13/cobra"

func (app *App) teamCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "team",
		Aliases: []string{"t", "teams"},
		Short:   "See Claude Code agent teams: their leads, teammates, and tasks",
		Long: `Commands for Claude Code's agent teams, read from ~/.claude/teams and the shared
task lists under ~/.claude/tasks. claude agents lists only a team's lead; these
show its teammates and their tasks too. Without a command, runs team ls.`,
	}
	ls := app.teamLsCommand()
	// ls's flags are shared, so -a and -o set the same values either way.
	cmd.Flags().AddFlagSet(ls.Flags())
	cmd.ValidArgsFunction = ls.ValidArgsFunction
	cmd.RunE = func(cmd *cobra.Command, args []string) error { return ls.RunE(cmd, args) }
	cmd.AddCommand(ls)
	return app.withAccount(cmd)
}
