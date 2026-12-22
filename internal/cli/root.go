// Package cli is the claudes command line.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/uvw/claudes/internal/claude"
	"github.com/uvw/claudes/internal/render"
	"github.com/uvw/claudes/internal/shell"
	"github.com/uvw/claudes/internal/version"
)

// Main runs claudes and returns its exit code.
func Main(args []string) int { return newApp().Run(args) }

// fixesConfig reports whether command still runs with a broken config.yaml:
// config and doctor help repair it, and the rest read nothing from it. A
// shell profile runs init and completion, so failing them would put the error
// in every new shell.
func fixesConfig(command string) bool {
	switch command {
	case "config", "doctor", "help", "-h", "--help", "--version",
		"init", "completion", "skill", cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd:
		return true
	}
	return false
}

// chooseColors applies --color, which wins over the environment variables
// Run read colors from.
func (app *App) chooseColors(mode string) {
	if mode == "auto" {
		return
	}
	var env []string
	if app.Environ != nil {
		env = app.Environ()
	}
	app.colors, app.errColors = render.Choose(mode, app.Out, env), render.Choose(mode, app.Err, env)
}

// Run runs claudes with app's dependencies and returns the exit code.
func (app *App) Run(args []string) int {
	var env []string
	if app.Environ != nil {
		env = app.Environ()
	}
	app.colors, app.errColors = render.Detect(app.Out, env), render.Detect(app.Err, env)
	root := app.rootCommand()
	if passThrough(root, args) {
		if len(args) > 0 && args[0] == "--" {
			args = args[1:]
		}
		if err := app.Exec(claude.ConfigDir{}, "claude", append([]string{"agents"}, args...)...); err != nil {
			app.errorLine("claudes: cannot run claude agents: %v", err)
			return 1
		}
		return 0
	}
	if app.setupErr != nil {
		app.errorLine("claudes: %v", app.setupErr)
		return 1
	}
	if app.configErr != nil && !fixesConfig(commandName(args)) {
		app.errorLine("claudes: %v", app.configErr)
		fmt.Fprintln(app.Err, "Fix it with: claudes config edit")
		return 1
	}
	if name := os.Getenv("CLAUDES_LOG"); name != "" {
		if err := app.setLogLevel(name); err != nil {
			app.warn("claudes: %v", err)
		}
	}
	ctx, stop := app.Interrupt(context.Background())
	defer stop()
	// After the first Ctrl-C, commands finish the session in hand, which runs
	// under context.WithoutCancel, and report. A second one ends claudes at
	// once.
	go func() {
		<-ctx.Done()
		stop()
	}()
	root.SetArgs(args)
	root.SetOut(app.Out)
	root.SetErr(app.Err)
	if args[0] == cobra.ShellCompRequestCmd || args[0] == cobra.ShellCompNoDescRequestCmd {
		// Cobra notes each completion's directive on stderr, and not every
		// shell's completion script hides it.
		root.SetErr(io.Discard)
	}
	defer app.unlock()
	defer app.printReport()
	err := root.ExecuteContext(ctx)
	app.record(func(r *report) {
		switch {
		case ctx.Err() != nil && !app.endsOnInterrupt:
			r.Error = "interrupted"
		case err != nil && !errors.Is(err, errSomeFailed) && !errors.Is(err, errReported):
			r.Error = err.Error()
		}
	})
	switch {
	case ctx.Err() != nil && app.endsOnInterrupt && err == nil:
		return 0
	case ctx.Err() != nil:
		fmt.Fprintln(app.Err)
		app.errorLine("claudes: interrupted. Some sessions may already be stopped or restarted: check claudes ls")
		return exitInterrupted
	case err == nil:
		return 0
	case errors.Is(err, errSomeFailed):
		return exitSomeFailed
	case errors.Is(err, errReported):
		return exitFailed
	}
	app.errorLine("claudes: %s", shell.PrintableText(err.Error()))
	return exitCode(err)
}

// commandName is the first argument after claudes' own -v, --verbose, and
// --color, or "" when there is none.
func commandName(args []string) string {
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "-v", a == "--verbose", strings.HasPrefix(a, "--verbose="), strings.HasPrefix(a, "--color="):
		case a == "--color":
			i++ // its value
		default:
			return a
		}
	}
	return ""
}

// passThrough reports whether the arguments belong to claude agents: no
// arguments, a first argument of --, or a first argument that is not one of
// claudes' own. The -- form keeps working when claudes adds a command that
// claude agents also has.
func passThrough(root *cobra.Command, args []string) bool {
	if len(args) == 0 || args[0] == "--" {
		return true
	}
	first := commandName(args)
	switch first {
	case "", "-h", "--help", "help", "--version", "completion",
		cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd:
		return false
	}
	for _, c := range root.Commands() {
		if c.Name() == first || slices.Contains(c.Aliases, first) {
			return false
		}
	}
	return true
}

func (app *App) rootCommand() *cobra.Command {
	color := &choiceFlag{value: "auto", of: render.ColorModes}
	root := &cobra.Command{
		Use:   "claudes",
		Short: "A pocketknife for your Claude Code sessions",
		Long: `Claudes closes gaps in Claude Code: it takes sessions to another computer, finds
old ones, keeps running ones up to date, and cleans up after them. It goes
online only for claudes upgrade.

Run it with no command, or with arguments that are not a Claudes command, and it
runs claude agents with those arguments. claudes -- ARGS always does, even when
ARGS starts with a Claudes command.

Bulk commands leave pinned sessions alone unless you add --pinned or name them.
Pins are the same as Ctrl+T in agent view.`,
		Version:       version.Build(),
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			app.chooseColors(color.value)
			if verbose, _ := cmd.Flags().GetBool("verbose"); verbose {
				if err := app.setLogLevel("debug"); err != nil {
					return err
				}
			}
			app.log().Debug("config", "path", app.ConfigPath)
			if err := app.chooseAccounts(cmd); err != nil {
				return err
			}
			if len(args) == 0 && cmd.Annotations[listsBare] != "" {
				return nil
			}
			app.startReport(cmd)
			return app.lock(cmd)
		},
	}
	root.PersistentFlags().BoolP("verbose", "v", false, "log each claude call and step to stderr")
	root.PersistentFlags().Var(color, "color", "color text output: auto, always, or never")
	_ = root.RegisterFlagCompletionFunc("color", cobra.FixedCompletions(render.ColorModes, cobra.ShellCompDirectiveNoFileComp))
	root.AddCommand(
		app.withAccount(app.lsCommand()),
		alone(app.reports(app.withAccount(app.pinCommand(true)))),
		alone(app.reports(app.withAccount(app.pinCommand(false)))),
		alone(app.reports(app.withAccount(app.restartCommand()))),
		alone(app.reports(app.withAccount(app.hopCommand()))),
		alone(app.reports(app.withAccount(app.pauseCommand()))),
		alone(app.reports(app.withAccount(app.resumeCommand()))),
		alone(app.reports(app.withAccount(app.pingCommand()))),
		alone(app.reports(app.withAccount(app.stopCommand()))),
		app.withAccount(app.logsCommand()),
		app.withAccount(app.attachCommand()),
		shortcut("info", app.withAccount(app.sessionShowCommand()), "session show"),
		app.withAccount(app.whereCommand()),
		alone(app.reports(app.withAccount(app.gcCommand()))),
		app.skillCommand(),
		app.configCommand(),
		app.doctorCommand(),
		app.sessionCommand(),
		app.teamCommand(),
		app.mcpCommand(),
		app.cdCommand(),
		app.initCommand(),
		app.upgradeCommand(),
	)
	root.SetGlobalNormalizationFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		if name == "as" {
			name = "account"
		}
		return pflag.NormalizedName(name)
	})
	// pwsh names PowerShell here, as in claudes init pwsh. The completion
	// scripts write to the output set when they are made, so set it first.
	root.SetOut(app.Out)
	root.SetErr(app.Err)
	root.InitDefaultCompletionCmd()
	if ps, _, err := root.Find([]string{"completion", "powershell"}); err == nil && ps.Name() == "powershell" {
		ps.Aliases = append(ps.Aliases, "pwsh")
	}
	// Flag help wraps to fit 80 columns, as the rest of the help does.
	root.SetUsageTemplate(strings.NewReplacer(
		".LocalFlags.FlagUsages", ".LocalFlags.FlagUsagesWrapped 80",
		".InheritedFlags.FlagUsages", ".InheritedFlags.FlagUsagesWrapped 80",
	).Replace(root.UsageTemplate()))
	return root
}

// shortcut puts cmd, a command that lives deeper in the tree, at the top
// under name.
func shortcut(name string, cmd *cobra.Command, path string) *cobra.Command {
	_, args, _ := strings.Cut(cmd.Use, " ")
	cmd.Use = strings.TrimSpace(name + " " + args)
	cmd.Short = "Same as claudes " + path
	return cmd
}
