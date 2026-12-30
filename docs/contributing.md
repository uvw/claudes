# Contributing to Claudes

## Design rules

1. One package per concern under `internal/`, named with one lowercase word,
   with a doc comment that states its concern. `cli` holds three kinds of file:
   `root.go`; `app.go` and the `app_<concern>.go` files, which hold what the
   commands share; and one file per command, named for its path, such as
   `session_mv.go`. Code that needs neither `App` nor cobra goes in the package
   of its concern, when that package is more than a helper for one command.
   `cli` imports the other packages, and none of them imports `cli`.
   `AGENTS.md`, "Package layout", lists the rules and the tests that check them.
2. The `claude` command line is reached only through the `claude.Agents`
   interface, and the terminal handoffs (`logs`, `attach`, passthrough, and
   `session resume`) only through `cli.App.Exec`, so every command can be tested
   with a fake.
3. Each file and directory Claudes reads or writes belongs to one package, and
   only that package opens it; the others call it.

   | File or directory                                                                                                      | Owner                  |
   | ---------------------------------------------------------------------------------------------------------------------- | ---------------------- |
   | `~/.claude/jobs/`, `pins.json` and each job's `state.json` among them                                                  | `internal/jobs`        |
   | `~/.claude/projects/`, and each session's `file-history`, `session-env`, and `debug` log                               | `internal/transcripts` |
   | `~/.claude/teams/` and `~/.claude/tasks/`                                                                              | `internal/teams`       |
   | `~/.claude.json`, for its MCP keys and the feature flags Claude Code caches                                            | `internal/claude`      |
   | `~/.claude/settings.json`, and a directory's `.claude/settings.json` and `.claude/settings.local.json`                 | `internal/mcp`         |
   | `.mcp.json` files                                                                                                      | `internal/mcp`         |
   | `~/.claude/plugins/installed_plugins.json`, and each plugin's `.mcp.json`, `.claude-plugin/plugin.json`, and MCP files | `internal/mcp`         |
   | `managed-mcp.json`                                                                                                     | `internal/mcp`         |
   | cswap's `sequence.json` and the profile directories under its `sessions`, read only                                    | `internal/cswap`       |
   | `moves.json`, in Claudes' state directory                                                                              | `internal/transcripts` |
   | Session archives, which `session export` writes and `session import` reads                                             | `internal/transcripts` |
   | `trashed.json`, in Claudes' state directory, and the system trash                                                      | `internal/trash`       |
   | `run.lock`, in Claudes' state directory                                                                                | `internal/files`       |
   | `arrivals`, in Claudes' state directory                                                                                | `internal/cli`         |
   | The park file                                                                                                          | `internal/park`        |
   | `config.yaml`                                                                                                          | `internal/config`      |
   | The directories Claudes keeps its own files in                                                                         | `internal/paths`       |
   | The cached `claude --version`                                                                                          | `internal/compat`      |
   | The installed agent skill                                                                                              | `internal/cli`         |

   Nothing in Claudes writes `~/.claude.json`, the settings files, `.mcp.json`
   files, plugin files, `managed-mcp.json`, or cswap's files. Each account's
   Claude Code directory holds the same files as `~/.claude`, with the same
   owners.

4. Side effects the tests replace (the clock, sleeping, Ctrl-C, stopping a
   process, exec, and the environment) are fields on `cli.App`, and only
   `cli/app.go` wires the real ones. Each one's real code lives in the package
   of its concern, such as `procs.Terminate`, or in an `app_` file when only
   `cli` needs it, such as the signals in `app_signals.go`.
5. Code that differs by platform goes in `_unix.go` and `_windows.go` files with
   build tags, never in runtime checks.
6. Keep to the README's [goals and non-goals](../README.md#goals-and-non-goals):
   Claudes closes gaps in Claude Code, a few small jobs done right. It never
   carries a session across the user's trust boundary, does not orchestrate
   agents, and supports no other coding agent. Decision 29 in
   [decisions.md](decisions.md) says why.
7. Unknown commands pass through to `claude agents`. A new Claudes command name
   or alias hides a `claude agents` argument of the same name, so check
   `claude agents --help` before adding one.
8. Safeguards, such as `--wait`, `--confirm`, and `--dry-run`, are flags, never
   defaults: a command does what you typed
   ([decision 6](decisions.md#6-safeguards-are-opt-in)).

## Docs

The README's [Documentation](../README.md#documentation) table lists the docs
for users, and its [Development](../README.md#development) section the rest.
Update a doc in the same change as the code it describes.

1. `README.md` is the front page: the gaps Claudes closes today, installing it,
   and a table of every command. Keep it short; detail goes in the user docs
   below it. `docs/install.md` covers installing, shell setup, and the agent
   skill, `docs/guide.md` how commands act and stay safe, and
   `docs/reference.md` output, exit codes, configuration, and files. The
   installers print a link to the README's `#shell-setup` section, so that
   heading stays in the README.
2. `docs/decisions.md` records each settled choice, why, and the alternatives.
   It holds only what matters for the tool's design, behavior, critical
   operations, and safety, and that the code and the other docs do not already
   say. How Claudes renders a path or a table, which library it uses, and how CI
   and releases run are evident elsewhere and get no entry. Give each entry its
   why and the alternatives weighed, with any measurements, and link the guide
   or the reference for the rule itself. It is a living record: when a choice
   changes, rewrite its entry rather than adding one that replaces it, and keep
   the index table in step. Never reuse a number, since issues and pull requests
   cite them.
3. GitHub issues hold features, ideas, bugs, and other open work. Close one when
   it's done, or when a decision settles it.
4. `docs/handoffs.md` holds work one machine leaves for another, such as a
   Windows check made on a Mac, and the prompt that resumes the work.
5. `skills/claudes/SKILL.md` is the agent skill, and it ships in the binary:
   `claudes skill` prints it, and `npx skills add uvw/claudes` reads it from the
   repository. Update it in the same change as any command, flag, or safety rule
   it describes.

When you raise `compat.Tested`, check each row of the README's
[Today's gaps](../README.md#todays-gaps) against that Claude Code, and update
the date and version above the table. A row goes when Claude Code closes its
gap: a stale row is worse than none. The website has the same table in
`site/src/landing/gaps.ts`, so change both: its build fails when the two differ,
or when the version is older than the newest one in `compat.Tested`.

The [website](#website) publishes the user docs and the README's "Commands"
section, and its landing page shows the README's example output and install
commands. Edit them here, never in `site/`.

The README opens with `docs/demo/demo.gif`. When a command it shows changes its
output, run `hack/demo.sh`, which needs Docker, to render it again from
`docs/demo/demo.tape`. It runs against the made-up sessions and transcripts
`docs/demo/setup.sh` makes, so a new scene that needs more adds them there.

Say "directory", "dir" in column headers and placeholders such as `DIR`, or
"path" for a full path, in docs, help, messages, and code comments alike. Never
say "folder".

"Claudes" is a name, so write it with a capital letter in docs, help, and
messages. Write it in lowercase only as code: the command, a file, a URL, or the
`claudes:` that starts an error. "Claude" is the model, and "Claude Code" the
tool Claudes works with.

Tell the reader what a job costs and where its data goes, when either is a fair
question. Never suggest that Claudes encrypts, protects, or uploads anything.

Prettier wraps Markdown at 80 columns. Run
`tools/node_modules/.bin/prettier --write` on a doc after editing it rather than
wrapping by hand.

## Checks

Run all of these before you commit, and keep them clean, with zero warnings:

```sh
gofmt -l .
go mod tidy -diff
go -C tools mod tidy -diff
go mod verify
go vet ./...
GOOS=windows go vet ./...
go test -race "-coverprofile=coverage.out" ./...
bash .github/workflows/hack/coverage.sh 80 coverage.out
go tool "-modfile=tools/go.mod" staticcheck ./...
GOOS=windows "$(go tool "-modfile=tools/go.mod" -n staticcheck)" ./...
GOOS=linux golangci-lint run ./...
GOOS=darwin golangci-lint run ./...
GOOS=windows golangci-lint run ./...
go tool "-modfile=tools/go.mod" govulncheck ./...
go run hack/notices.go --check
goreleaser build --snapshot --clean
zizmor --offline .
gitleaks git --redact .
npm ci --prefix tools --ignore-scripts
tools/node_modules/.bin/prettier --check .
tools/node_modules/.bin/markdownlint-cli2
bash .github/workflows/hack/release-notes.sh test
bash .github/workflows/hack/changes.sh test
npm run check --prefix site
npm run build --prefix site
```

Both `go mod tidy -diff` commands and `gofmt -l` must print nothing. The quotes
keep PowerShell from splitting a flag at its dot. PowerShell also has no
`GOOS=windows command` form: run `$env:GOOS = "windows"` first, then the
command, then `Remove-Item Env:GOOS`. The coverage line needs bash, which Git
for Windows provides. The Windows staticcheck line runs a staticcheck built for
this machine, since `GOOS=windows go tool` would build one for Windows.

Every tool the checks run has a pinned version. These pins are updated or
checked each week:

1. staticcheck, govulncheck, and go-licenses are `tool` lines in `tools/go.mod`,
   a module of its own, so their dependencies stay out of the `go.mod` Claudes
   ships, its notices, and the govulncheck scan. `go tool -modfile=tools/go.mod`
   builds each from that module and runs it on this one. Dependabot updates
   them.
2. Prettier and markdownlint-cli2 are in `tools/package.json`, and `npm ci`
   installs the versions `tools/package-lock.json` locks. Dependabot updates
   them. The `overrides` entry there pins katex, which markdownlint-cli2 pulls
   in, to a release with a security fix. Remove it once markdownlint-cli2 pulls
   in a fixed katex on its own.
3. The website's packages are in `site/package.json`, pinned the same way.
   Dependabot updates them.
4. goreleaser, golangci-lint, syft, zizmor, gitleaks, and komac stay pinned in
   the workflows, each written once per workflow. The weekly Tool pins workflow
   (`.github/workflows/tool-pins.yaml`) keeps an issue labeled `tool-pins` open
   while any of them is behind its latest release, and opens one when the check
   itself fails. A pull request that changes `.github/workflows/` gets a dry run
   of it.

Node, the Go toolchain, and the demo's VHS image are raised by hand instead,
since no weekly check fits them:

1. Node runs at the major version in `tools/.nvmrc`, an LTS line, and setup-node
   takes its newest release. Raise it when that line leaves active LTS.
2. The Go toolchain is the `go` line in `go.mod`, which setup-go and
   `GOTOOLCHAIN=auto` both read. Raise it when a Go release comes out.
3. The demo's VHS image is pinned by tag and digest in `hack/demo.sh`. Raise it
   when you render the demo again, since no check runs it.

`goreleaser build` needs [goreleaser](https://goreleaser.com/install/) and
builds every release target. `hack/notices.go` builds go-licenses from
`tools/go.mod`, and fails on a license outside its allowlist. It lists each
module's license, repository, and full license text, but no versions, so a
version bump leaves the file unchanged. When a module comes or goes, or its
license changes, run it without `--check` to rewrite
`docs/third-party-notices.txt`.

[golangci-lint](https://golangci-lint.run/welcome/install/) needs v2.15.0 or
later, the first to read Go 1.27's packages. It runs once for each `GOOS`, as CI
does, since each platform's files build only for it. It runs the default linters
(errcheck, govet, ineffassign, and unused), plus copyloopvar, errorlint,
misspell with US spelling, nilerr, unparam, and usestdlibvars. `.golangci.yaml`
lists what it leaves out, and why, including staticcheck, which runs on its own.
[zizmor](https://docs.zizmor.sh/installation/) and
[gitleaks](https://github.com/gitleaks/gitleaks#installing) need installing at
the versions `.github/workflows/ci.yaml` pins. zizmor runs offline, as in CI, so
it needs no token; the weekly Security workflow runs its online audits.
`.markdownlint-cli2.yaml` lists the files markdownlint-cli2 checks and the paths
it skips.

CI runs the Go checks on Linux and Windows, each on Intel and Arm, and on macOS,
except `gofmt`, which skips Windows. Windows on Arm runs the tests without the
race detector, which Go lacks there. The coverage floor of 80%
(`.github/workflows/hack/coverage.sh`) and govulncheck run on Linux on Intel,
and the notices, the Markdown checks, zizmor, and gitleaks on Linux. Linux and
Windows on Intel, and macOS, also build and run the release binary
(`.github/workflows/hack/smoke.sh`) and install it with its install script.
macOS does that inside its Go job, on Intel; `.github/workflows/ci.yaml` says
why. A release tests all six archives. A finding from zizmor or gitleaks fails
CI.

A pull request needs two checks to merge: "CI (all green)", which fails unless
every job CI needed passed, and "Pull request title", a workflow of its own
(`.github/workflows/pr-title.yaml`), so editing the title or the description
never restarts CI.

CI skips the Go, release build, and golangci-lint jobs when no file a change
touches can affect them, as in a change to these docs. The list of such files is
at the top of `.github/workflows/hack/changes.sh`, and any file not on it runs
every job. When you make a test, a build, or a check read another file, make
sure the list doesn't match it; `changes.sh test` checks the script, and CI runs
it.

CI builds the website only when a change touches `site/`, `docs/`, the README,
`internal/compat/compat.go`, the Node version, or CI itself. The same script
holds that list.

The release pull request runs every job. A release runs every job but the
website's, since no archive contains the site.

The weekly Security workflow (`.github/workflows/security.yaml`) runs CodeQL,
and runs zizmor and govulncheck again for what arrives between pushes. The
weekly Fuzz workflow fuzzes the targets [Tests](#tests) lists. Workflow steps
longer than a few lines live in `.github/workflows/hack/`, so they run the same
way locally.

## Website

`site/` is the website, <https://uvw.github.io/claudes/>, an Astro Starlight
project:

```sh
npm ci --prefix site --ignore-scripts   # once, and after the lockfile changes
npm run dev --prefix site               # http://localhost:4321/claudes/
npm run check --prefix site             # type checks
npm run build --prefix site             # builds into site/dist
npm run preview --prefix site           # serves site/dist
```

1. **The docs in `docs/` are the only source.** `site/src/pages.ts` lists the
   ones the site publishes, with each page's address, title, and description.
   The build renders them, drops their top heading, and rewrites their links: to
   another page for a published doc, and to GitHub for any other file.
2. **The landing page reads the README.** It takes its terminal output from the
   README's `console` blocks and checks its install commands against the README,
   so a change there can fail the site's build. `site/src/landing/` holds that,
   and the script that draws the sessions' lines. [Docs](#docs) says how its
   "Today's gaps" table stays true.
3. **The build checks itself.** It fails on a broken link or anchor, in the site
   or into the repository, on a character the site's font lacks, and on a code
   block without a language. Use `console` for a session, with `$` and a space
   before each command, so the Copy button takes the commands and leaves the
   output.
4. **The font is built by hand.** `site/src/fonts/` holds Cell Mono, a subset of
   Iosevka Term with redrawn box-drawing characters, and its license.
   `site/hack/fonts.py` says how to add a character and build it again.
5. **The accent color means one thing:** a session on an old version. Use it for
   nothing else. `site/src/code/` holds the colors of code, and the grammars
   that mark commands and flags.
6. **The social preview** is `site/public/assets/social-preview.png`, a
   screenshot of a page only `npm run dev` serves.
   `site/src/social/SocialPreview.astro` says how to take it.
7. `site/go.mod` makes the site a Go module of its own, with no code. It keeps
   npm packages out of `./...`, and the site out of what `go install` downloads.

CI's Website job builds the site on a pull request that touches it or the docs,
and "CI (all green)" needs it, so a site that does not build cannot merge. On
`main`, `.github/workflows/pages.yaml` builds it again and publishes it
([releasing.md](releasing.md#repository-settings)).

`site/package.json` overrides `css-what` and `domutils`, because `svgo`, which
Astro pulls in, asks for versions with security advisories. Drop both overrides
once `npm view svgo dependencies` and `npm view css-select dependencies` ask for
css-what 8 or later and domutils 4.1 or later.

A pull request that changes only the site is `docs(site)` or `ci(site)`. `feat`
or `fix` in its title would release a new Claudes with nothing new in it.

## Tests

Write tests alongside the code. Every behavior a user relies on gets a test that
fails without it, and CI keeps total coverage at 80% or more.

1. Command flows run in `internal/cli` tests against a fake `claude.Agents`, a
   temporary jobs directory, and a temporary park file. The fake accepts only an
   8-character job id for `stop`, `respawn`, and `rm`, as the real command line
   does, and models stops that land late and the host session dying.
2. `test/e2e` builds the real `claudes` and a fake `claude`
   (`test/e2e/fakeclaude`), puts only the fake on `PATH`, and runs the binary as
   a subprocess. It covers what the in-process fake cannot: process launch, the
   environment, exit codes, quoting, and the files Claudes writes. It runs on
   Linux, macOS, and Windows, and `cmdshim_windows_test.go` checks npm's
   `claude.cmd` shim.
3. `internal/jobs` tests check `pins.json` byte for byte against the format
   agent view writes.
4. `internal/procs` tests stop stand-in processes named `claude`, never a real
   session.
5. `internal/compat` parses samples of the real `claude agents --json` and
   `state.json` in its `testdata`. `TestLiveClaude` reads the real ones, and
   runs only in CI with `CLAUDES_LIVE_CLAUDE` set, so a local `go test` never
   reaches your own Claude Code. The weekly Compatibility workflow sets it
   through `.github/workflows/hack/compat-live.sh`, which starts a background
   job and so runs only in CI.
6. Fuzz targets check what must hold for any input:
   1. `internal/shell`: every word Claudes quotes, and every command it prints,
      reaches sh, bash, zsh, and pwsh unchanged. Each target runs the shells
      installed, and skips when there are none.
   2. `internal/transcripts`: no transcript bytes panic the readers, a session
      is empty or its tally complete only when every line earns it, search's
      needles skip no line its query matches, and the path mapper maps a path
      only under a rule's new path, keeps every line JSON, and leaves a record
      with no mapped path byte for byte.
   3. `internal/target`: no typed target panics, each picks only the sessions
      its rules name, and an ambiguous one is an error.

   `go test` runs only each target's seeds. To fuzz one, give its package and
   name:

   ```sh
   go test ./internal/shell -run '^$' -fuzz '^FuzzPOSIXCommands$' -fuzztime 1m
   ```

   A failing input lands in the package's `testdata/fuzz/<target>`. Commit it
   with the fix, and `go test` runs it from then on. The weekly Fuzz workflow
   (`.github/workflows/fuzz.yaml`) fuzzes every target for four minutes through
   `.github/workflows/hack/fuzz.sh`. When one fails, it uploads the failing
   inputs and opens an issue labeled `fuzz`.

7. Untested on purpose: the terminal `claude.Exec` hands over. Check it by hand
   in a terminal, on each platform it changes. On Windows, where Claudes waits
   for the child instead of becoming it, a test checks that the child ends with
   Claudes while what the child started does not.

## Pull requests

Changes reach `main` through pull requests, which squash-merge. The pull request
title becomes the commit on `main`, so it follows the commit rules below; CI
checks it.

With write access to the repository:

1. Branch from `main`: `git switch -c fix/short-name`.
2. Open the pull request with `gh pr create --fill`, then turn on auto-merge
   with `gh pr merge --squash --auto`. It merges once both required checks pass.
3. Dependabot opens grouped pull requests weekly, and
   [releasing.md](releasing.md#how-a-release-happens) says how their titles pass
   the check. Read the changelog of anything that changes behavior before you
   merge.

### From a fork

Without write access, work from a fork:

1. Fork `uvw/claudes`, clone your fork, and branch from `main`.
2. Run the [checks](#checks), then open the pull request against `uvw/claudes`
   with `gh pr create --fill`.
3. On your first pull request, CI waits until a maintainer approves its runs.
   Later ones run on every push. Runs from a fork get a read-only token and none
   of the repository's secrets.
4. A maintainer merges it once both required checks pass. You cannot turn on
   auto-merge yourself.

## Releases

Releases are automated from `main`: release-please keeps a pull request titled
`chore(main): release X.Y.Z`, and merging it tags, builds, and publishes the
release. [releasing.md](releasing.md) is the runbook.

## Commits

Use Conventional Commits with a scope: `type(scope): subject`, with the subject
in lowercase imperative and no closing period, for example
`fix(cli): skip pinned sessions in gc`. Types are `feat`, `fix`, `perf`, `docs`,
`test`, `refactor`, `ci`, and `chore`. `feat` and `fix` decide the next version
and appear in the changelog. The scope names the area: the package's name for
code under `internal/`, such as `cli` or `transcripts`; `e2e` for `test/e2e`;
`skill` for `skills/claudes`; `site` for the website; `hack` for the developer
tools; `deps` for Dependabot's updates; and `release` or `docs`. Leave the scope
out only when a commit spans several areas. Keep the body to one or two
sentences about what changed and why.
