package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (app *App) hopCommand() *cobra.Command {
	var f lifecycleFlags
	cmd := &cobra.Command{
		Use:   "hop TARGET... ACCOUNT",
		Short: "Move running sessions to another account",
		Long: `Move running sessions to another account, as claudes restart --to does. The
last argument is the account. One that names no account stops hop before it
changes anything, so a forgotten account is never read as a session.`,
		Args: cobra.MinimumNArgs(2),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
			sessions, directive := app.completeSessions(runningSession, false)(cmd, args, toComplete)
			accounts, _ := app.completeAccounts(cmd, args, toComplete)
			return append(sessions, accounts...), directive
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			last := args[len(args)-1]
			if _, err := app.destination(last); err != nil {
				return refusal(fmt.Errorf("the last argument is the account to move to: %w", err))
			}
			f.to = last
			return app.restart(cmd.Context(), args[:len(args)-1], &f)
		},
	}
	f.addCommon(cmd, app.completeSkip(runningSession))
	f.addWait(cmd, app.waitTimeout())
	f.addPing(cmd, app.pingPrompt(defaultPing), app.Config.Restart.Ping.On)
	f.addInteractive(cmd, "move named interactive sessions too, and print their resume commands",
		"move named interactive sessions too, and resume them in the background")
	app.addForce(cmd, forceUsage)
	app.addParallel(cmd, &f.parallel)
	return cmd
}
