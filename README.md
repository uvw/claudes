# Claudes

**A pocketknife for your Claude Code sessions.**

[Website and docs](https://uvw.github.io/claudes/)

Claude Code moves fast and leaves gaps. Claudes aims to close the ones you hit
today: take a session to another computer, keep a dozen of them up to date, and
find last week's without burning tokens on "search every transcript on this
machine for that lock race". As Claude Code closes a gap itself, the blades
change.

![Claudes marking outdated sessions (old), restarting them and pinging the busy
one while the pinned one stays put, pausing and resuming sessions, searching
past sessions for a lock race, listing running sessions and those stopped today,
sorting past sessions with triage, and previewing a session gc
cleanup](docs/demo/demo.gif)

## Today's gaps

As of December 22, 2026, and Claude Code 2.1.355.

| You want to                                                          | Claude Code                          | Claudes                                         |
| -------------------------------------------------------------------- | ------------------------------------ | ----------------------------------------------- |
| [Take a local session to another computer](#take-a-session-with-you) | Brings cloud sessions down           | `session export`, `session import`              |
| [Find a session by what was said in it](#find-an-old-session)        | Can read the transcripts, for tokens | `session search`, for none                      |
| [Restart sessions after an update](#keep-them-running)               | Restarts one, or all of them         | Restarts the outdated ones, and skips your pins |
| [Message a running session from the shell](#more-blades)             | Has no command for it                | `ping`                                          |
| [Clean up old sessions](#clean-up-old-sessions)                      | Deletes a project's data             | `session gc`, by way of the trash               |

### Take a session with you

You started on the laptop, and now you're at your desk. Pack the session into
one file, and carry on where you left off. Windows, macOS, and Linux, in any
direction.

On the laptop, once the session has stopped:

```console
$ claudes session export api-refactor --handoff
asking api-refactor for a handoff note, which takes one model call
exported api-refactor (3f2a9c41) to C:\Users\you\src\api-refactor\api-refactor.claudes.zip
claudes: the archive holds everything the session saw, secrets included. Share it only as you would share those secrets.

On the other machine, import it with:
  claudes session import 'api-refactor.claudes.zip'
```

On the desktop, inside your clone of the repository:

```console
$ claudes session import ~/Downloads/api-refactor.claudes.zip --resume
imported api-refactor (3f2a9c41) to /home/you/src/api-refactor, with these paths mapped:

RULE        FROM                           TO                  PATHS
repository  C:\Users\you\src\api-refactor  ~/src/api-refactor  185
home        C:\Users\you                   ~                   2
```

Then the session opens there, and picks up where it stopped.

- **It fits the new computer.** Claudes maps the paths Claude Code reads to your
  clone, even from `C:\` to `/home`.
- **It remembers.** The conversation, the subagents' work, and the file history
  come along, so `/rewind` still works. Commit and push your changes first:
  those travel with git.
- **It gets its bearings.** With `--handoff`, your own Claude writes a note
  before the session leaves: the goal, where things stand, and what's next.
  `--resume` hands it over on arrival.
- **It stays yours.** Claudes writes a file, tells you where it is and what's in
  it, and stops there. It never sends your sessions anywhere. The file holds
  everything the session saw, secrets included. Encrypt it, copy it, or hand it
  to a script: the next step is yours.

### Find an old session

"Which session fixed that lock race on Monday?" Asking Claude to read every
transcript costs tokens. Claudes searches them on your computer for none, then
resumes the one you pick, from any directory. Claudes greps, Claude reasons.

```console
$ claudes session search lock race -l week
ID        ACTIVE  WHERE   DIR           NAME         MATCH
a1b2c3d4  1d      you     ~/src/api     cache-fix    …I think it is a lock race in the writer
b2c3d4e5  2d      claude  ~/src/ingest  ingest-perf  The lock is held across the network call. A race shows up only under…

Resume the first with:
  claudes session resume a1b2c3d4
```

### Keep them running

Claude Code can restart all your background sessions after an update. Claudes
restarts the right ones: only those on the old version, never the ones you
pinned. With `--ping`, it tells any it caught mid-turn to carry on.

```console
$ claudes ls
ID        PINNED  KIND  STATE    STATUS  AGENTS  AGE  VERSION        DIR                  NAME
c41d7e93  yes     bg    done     idle    -       40m  2.1.322 (old)  ~/src/release-notes  release-notes
5e9b2a64  -       bg    working  busy    -       15m  2.1.325        ~/src/flaky-tests    flaky-tests
3f2a9c41  -       bg    working  busy    3       1h   2.1.322 (old)  ~/src/api-refactor   api-refactor
8b7e1d02  -       bg    done     idle    -       4h   2.1.322 (old)  ~/src/docs           docs

(old): behind the installed Claude Code, see claudes restart --outdated

$ claudes restart --outdated --ping
Restarting 2 session(s):
  ID        STATUS  DIR                 NAME          NOTE
  3f2a9c41  busy    ~/src/api-refactor  api-refactor  will be pinged
  8b7e1d02  idle    ~/src/docs          docs
  restarted  api-refactor and pinged
  restarted  docs

Pinned, not restarted: release-notes. Add --pinned to include them. Named sessions replace the bulk selection, so name every session you want.
```

`api-refactor` was mid-turn with three subagents at work. Claudes stopped it,
resumed it on the new version, and told it to pick up where it left off. The
pinned `release-notes` stayed put, and `flaky-tests`, already current, kept
working. Add `--dry-run` to see the plan first.

Shutting down instead? Pause them, and bring them back after:

```bash
claudes pause            # stop background sessions and remember them
claudes resume --ping    # bring them back; the mid-turn ones carry on
```

`pause` leaves out pinned sessions, the ones in your terminals, and leads of an
agent team. Add `--pinned` for the pinned ones, and `--interactive` for the ones
in your terminals, which come back with the commands it prints. To pause a lead,
name it along with every other session you want.

### Clean up old sessions

Transcripts pile up under `~/.claude` by the gigabyte. See where the space went,
sort out what's worth keeping, and sweep the rest:

```bash
claudes session du --top 10     # disk use by directory, and the 10 biggest
claudes session triage          # sort sessions into remove, review, and keep
claudes session gc --dry-run    # empty sessions, old copies, and leftovers
claudes session gc              # move them to the system trash
claudes session gc --junk       # also one-prompt and claude -p one-shots
```

They go to the system trash. `claudes session restore ID` puts one back; on
Windows, the Recycle Bin does. `triage` prints the `session gc` command for its
remove pile, and the [agent skill](#agent-skill) teaches an agent to judge the
review pile for you.

## More blades

- `claudes session mv`: The work outgrew its directory. Copy the session to the
  new one, and resume it there.
- `claudes hop`: Move running sessions to another account.
- `claudes ping`: Send a session a message without opening it. If it's running,
  that interrupts it.
- `claudes logs -f`: Follow a session's prompts, replies, and tools as they
  happen.
- `claudes team ls`: See an agent team's teammates and tasks, beyond the lead.
- `claudes mcp ls`: See which MCP servers a session has, and which are on.
- `claudes skill`: Teach your agent all of this, then just ask: "restart my
  agents after the update".

## What's missing?

Is there something you wish `claude` had a command for?
[Open an issue](https://github.com/uvw/claudes/issues). We'll gladly consider
it, and most likely build it.

## Quick start

```bash
claudes                          # open agent view, as claude agents does
claudes ls plan                  # sessions with "plan" in the name
claudes ls .                     # sessions run in this directory or below it
claudes ls -a                    # finished background sessions too
claudes session ls --since 2d    # every session from the last two days, past too
claudes session resume api       # resume a past session in its own directory
claudes session mv api ~/src/api # copy a session to another directory
claudes ping api docs -m "go on" # interrupt two sessions with a message
claudes logs -f api              # follow a session's prompts, replies, and tools
claudes stop api                 # stop one session
claudes cd api                   # jump to a session's directory (see Shell setup)
claudes doctor                   # check Claudes against the installed Claude Code
```

`restart`, `hop`, `pause`, `resume`, `gc`, `session gc`, `session restore`, and
`session import` take `--dry-run` to show their plan first. `ping`, `stop`,
`pin`, and `unpin` act on the sessions you name.

## Install

Claudes is an unofficial tool, not made by or affiliated with Anthropic. It's
one small binary, with nothing running in the background. It goes online only
when you run `claudes upgrade`.

It needs Claude Code with `claude agents` on `PATH`. `claudes doctor` names the
Claude Code versions Claudes was tested with, and says whether yours works.

macOS and Linux:

```bash
curl -fsSL https://github.com/uvw/claudes/releases/latest/download/install.sh | sh
```

Windows, in PowerShell:

```powershell
irm https://github.com/uvw/claudes/releases/latest/download/install.ps1 | iex
```

The script checks the download and installs it into `~/.local/bin`, or
`%LOCALAPPDATA%\Programs\claudes` on Windows. `claudes upgrade` moves to a newer
release later. With Homebrew on macOS or Linux, or with Go:

```bash
brew install uvw/tap/claudes
go install github.com/uvw/claudes/cmd/claudes@latest
```

With [Scoop](https://scoop.sh) on Windows:

```powershell
scoop bucket add uvw https://github.com/uvw/scoop-bucket
scoop install uvw/claudes
```

[Installing Claudes](https://github.com/uvw/claudes/blob/main/docs/install.md)
covers picking a version or a directory, installing by hand, checking a
download, and uninstalling. Then run `claudes doctor`.

### Shell setup

`claudes init` adds the shell function behind `claudes cd NAME`, and
`claudes completion` adds tab completion that offers session names.
[Shell setup](https://github.com/uvw/claudes/blob/main/docs/install.md#shell-setup)
has the lines for zsh, bash, fish, and PowerShell.

### Agent skill

`claudes skill --install` installs a skill that teaches a coding agent to use
Claudes, so you can ask it to "pin the docs session" or "take this session to my
other computer".
[Agent skill](https://github.com/uvw/claudes/blob/main/docs/install.md#agent-skill)
covers the other ways to install it.

## Commands

`claudes` with no command runs `claude agents`, and so does anything that is not
a Claudes command. `claudes COMMAND --help` describes each command's flags, and
[Using Claudes](https://github.com/uvw/claudes/blob/main/docs/guide.md) explains
how they act and keep work safe.

With several Claude accounts, such as the profiles
[claude-swap](https://github.com/realiti4/claude-swap) runs sessions in, every
command covers each account, and `--account ACCOUNT` (`-A`) narrows it to one.
[Accounts](https://github.com/uvw/claudes/blob/main/docs/guide.md#accounts) says
how Claudes finds them.

Running sessions, as agent view lists them, plus finished background ones with
`-a`:

| Command                   | What it does                                                                   |
| ------------------------- | ------------------------------------------------------------------------------ |
| `ls [TARGET...]`          | List them: pinned first, then busy, then newest                                |
| `where [TARGET...]`       | Print the directories of the sessions that match                               |
| `pin`, `unpin`            | Pin or unpin background sessions, as Ctrl+T does in agent view                 |
| `restart [TARGET...]`     | Restart named sessions, or every background one but pinned ones and team leads |
| `hop TARGET... ACCOUNT`   | Move sessions to another account                                               |
| `pause [TARGET...]`       | Stop sessions and park them for `resume`                                       |
| `resume [TARGET...]`      | Bring back parked sessions, or a stopped one                                   |
| `ping TARGET... [-m MSG]` | Send background sessions MSG, which interrupts a running one                   |
| `stop TARGET...`          | Stop sessions; `claudes resume NAME` brings a background one back              |
| `logs TARGET[/MATE]`      | Recent output; `-f` follows the transcript                                     |
| `attach TARGET`           | Open a running background session in this terminal                             |
| `gc [TARGET...]`          | Take sessions finished over 7 days ago off the list                            |
| `team ls [LEAD...]`       | Agent teams at work, with teammates and tasks                                  |

Every session with a transcript, past or running (`claudes s` and
`claudes sessions` are short for `claudes session`):

| Command                          | What it does                                                               |
| -------------------------------- | -------------------------------------------------------------------------- |
| `session ls [TARGET...]`         | List them, newest activity first, with their size                          |
| `session search QUERY...`        | Find them by their prompts, replies, and tool calls                        |
| `session show TARGET`            | Directory, branch, version, times, size, and last prompt                   |
| `session where TARGET...`        | Print their directories                                                    |
| `session resume TARGET [PROMPT]` | Resume one in its own directory, from anywhere                             |
| `session mv TARGET DIR`          | Copy one to another directory, so it resumes there                         |
| `session export TARGET`          | Pack one into an archive, to take to another computer                      |
| `session import FILE`            | Unpack an archive, with its paths mapped to this computer                  |
| `session du [TARGET...]`         | Disk space by directory; `--top N` for the biggest                         |
| `session triage`                 | Sort them into remove, review, and keep                                    |
| `session gc [TARGET...]`         | Move empty, copied, and leftover sessions to the trash                     |
| `session restore [TARGET...]`    | Put back what Claudes moved to the trash; on Windows, the Recycle Bin does |
| `cd TARGET`                      | Change to a session's directory (needs `init`)                             |

Setup and diagnostics:

| Command                      | What it does                                                |
| ---------------------------- | ----------------------------------------------------------- |
| `config`                     | Show or change settings in `config.yaml`                    |
| `mcp ls [TARGET]`            | List a session's MCP servers, and whether each is on        |
| `mcp profiles`               | List the MCP profiles in `config.yaml`                      |
| `doctor`                     | Check the installed Claude Code against Claudes             |
| `doctor env`                 | Print versions, file locations, and the variables           |
| `init bash\|zsh\|fish\|pwsh` | Print the shell function behind `claudes cd`                |
| `skill`                      | Print or install the agent skill                            |
| `completion SHELL`           | Print the completion script for bash, zsh, fish, powershell |
| `upgrade`                    | Install the latest release in place of this one             |

## Documentation

| Document                                                                       | What it covers                                                                             |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ |
| [Website](https://uvw.github.io/claudes/)                                      | The user docs as pages, with search                                                        |
| [Installing Claudes](https://github.com/uvw/claudes/blob/main/docs/install.md) | Every way to install, shell setup, the agent skill, and uninstalling                       |
| [Using Claudes](https://github.com/uvw/claudes/blob/main/docs/guide.md)        | Naming sessions, flags, safety, past sessions, moving them, teams, logs, MCP, and accounts |
| [Reference](https://github.com/uvw/claudes/blob/main/docs/reference.md)        | Output, exit codes, troubleshooting, configuration, and files                              |
| [Security](https://github.com/uvw/claudes/blob/main/docs/security.md)          | What Claudes reads, writes, and sends, reporting a problem, and checking a download        |
| [Changelog](https://github.com/uvw/claudes/blob/main/docs/changelog.md)        | What each release changed                                                                  |

## Development

You need Go at the version `go.mod` names; with `GOTOOLCHAIN=auto`, the default,
`go` fetches it.

```bash
go test ./...
goreleaser build --snapshot --clean
```

[Contributing](https://github.com/uvw/claudes/blob/main/docs/contributing.md)
has the rules for changes and
[the checks](https://github.com/uvw/claudes/blob/main/docs/contributing.md#checks)
to run before a commit, and
[AGENTS.md](https://github.com/uvw/claudes/blob/main/AGENTS.md) adds what a
coding agent needs.
[Decisions](https://github.com/uvw/claudes/blob/main/docs/decisions.md) says why
things are the way they are,
[Releasing](https://github.com/uvw/claudes/blob/main/docs/releasing.md) how
releases happen, and
[Handoffs](https://github.com/uvw/claudes/blob/main/docs/handoffs.md) what one
machine left for another. The
[third-party notices](https://github.com/uvw/claudes/blob/main/docs/third-party-notices.txt)
hold the licenses of the Go modules in the binary.

### Goals and non-goals

Claudes is a pocketknife for the Claude Code command line. Its goals:

1. Close the gaps Claude Code leaves today. Commands come, change, and go as it
   closes them itself.
2. Do a few small jobs right: do the boring part safely, and leave something the
   next step can use, whether that's a person, a script, or a model.
3. Act through the `claude` command and the files Claude Code keeps, and pass
   anything else to `claude agents`.
4. Stay safe to run against live work, as one small binary with no service
   behind it.
5. Never carry your sessions across your trust boundary. Claudes goes online
   only for `claudes upgrade`, and what your sessions hold goes only to your own
   Claude, when you ask.

Its non-goals:

1. Growing into an agent orchestrator or a multi-agent platform. Claudes does
   not plan work, split it across agents, or decide what a session does next.
2. Other coding agents, such as Copilot, Codex, or Pi. Claudes manages Claude
   Code only.
3. Encrypting, password-protecting, or uploading. Other tools do those well, and
   an archive is a plain file you can hand to them.

[Decision 29](https://github.com/uvw/claudes/blob/main/docs/decisions.md#29-claudes-is-a-tool-for-claude-code-and-nothing-else)
says why.

## License

[MIT](https://github.com/uvw/claudes/blob/main/LICENSE)
