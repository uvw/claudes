package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/uvw/claudes/internal/history"
	"github.com/uvw/claudes/internal/render"
	"github.com/uvw/claudes/internal/shell"
	"github.com/uvw/claudes/internal/target"
)

func (app *App) sessionWhereCommand() *cobra.Command {
	var one bool
	var out render.Format
	cmd := &cobra.Command{
		Use:   "where TARGET...",
		Short: "Print the directories of past and running sessions",
		Long: `Print the directories of the sessions the targets match, past or running. With
one match, prints the bare directory. With several, prints a table of each
session's id, directory, and name. A target that starts with ., ~, or / is a
path, and matches the sessions run in that directory or below it.

--one fails unless exactly one session matches, and claudes cd uses it. With
--one, a target that is exactly a name picks the newest session with that name.`,
		Args:              cobra.MinimumNArgs(1),
		ValidArgsFunction: app.completePast(false),
		RunE: func(cmd *cobra.Command, args []string) error {
			list, err := app.pastSessions(cmd.Context())
			if err != nil {
				return err
			}
			var picked []history.Session
			if one && len(args) == 1 && !target.IsPath(args[0]) {
				p, err := history.Pick(args[0], list)
				if err != nil {
					return err
				}
				picked = []history.Session{p}
			} else {
				under, err := inDirs(args, pastCwd)
				if err != nil {
					return err
				}
				if picked, err = target.Match(args, list, under); err != nil {
					return err
				}
			}
			if one && len(picked) > 1 {
				names := make([]string, len(picked))
				for i, p := range picked {
					names[i] = shell.Printable(p.Label()) + " (" + p.ShortID + ")"
				}
				return unmatched(fmt.Errorf("%d sessions match: %s. Name one", len(picked), strings.Join(names, ", ")))
			}
			if out != render.Text {
				return out.Encode(app.Out, picked)
			}
			found := make([]dirRow, len(picked))
			for i, p := range picked {
				found[i] = dirRow{id: p.ShortID, dir: p.Cwd, name: p.Label()}
			}
			return app.printDirs(found)
		},
	}
	cmd.Flags().BoolVar(&one, "one", false, "fail unless exactly one session matches")
	app.addOutput(cmd, &out, app.Config.Output.Format)
	return cmd
}
