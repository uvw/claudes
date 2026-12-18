package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/uvw/claudes/internal/render"
	"github.com/uvw/claudes/internal/shell"
	"github.com/uvw/claudes/internal/target"
)

func (app *App) whereCommand() *cobra.Command {
	var in string
	var out render.Format
	cmd := &cobra.Command{
		Use:   "where [TARGET...]",
		Short: "Print the directories of the sessions the targets match",
		Long: `Print the directories of the sessions the targets match. With one match, prints
the bare directory, so cd "$(claudes where NAME)" works. With several, prints a
table of each session's id, directory, and name. With -o json or yaml, prints
the same session objects as claudes ls.

A target with *, ?, or [ is a pattern over names and ids, such as 'plan*'. In
zsh, quote it, or alias claudes to noglob claudes. A target that starts with .,
~, or / is a path, and matches the sessions run in that directory or below it,
as -i does.`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 && in == "" {
				return errors.New("name a session, or a directory with -i DIR")
			}
			return nil
		},
		ValidArgsFunction: app.completeSessions(anySession, false),
		RunE: func(cmd *cobra.Command, args []string) error {
			installed, _ := app.Agents.Version(cmd.Context())
			rows, err := app.rows(cmd.Context(), true, installed)
			if err != nil {
				return err
			}
			if rows, err = keepIn(rows, in, rowCwd); err != nil {
				return err
			}
			picked := rows
			if len(args) > 0 {
				under, err := inDirs(args, rowCwd)
				if err != nil {
					return err
				}
				if picked, err = target.Match(args, rows, under); err != nil {
					return err
				}
			}
			if len(picked) == 0 {
				return unmatched(fmt.Errorf("no session runs in %s", shell.Printable(in)))
			}
			if out != render.Text {
				return out.Encode(app.Out, picked)
			}
			found := make([]dirRow, len(picked))
			for i, s := range picked {
				found[i] = dirRow{id: s.ID(), dir: s.Cwd, name: s.Label()}
			}
			return app.printDirs(found)
		},
	}
	cmd.Flags().StringVarP(&in, "in", "i", "", "only sessions run in this directory or below it")
	app.addOutput(cmd, &out, app.Config.Output.Format)
	return cmd
}
