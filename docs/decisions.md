# Decisions

Each entry names a settled choice about how claudes behaves or stays safe, links
to where the rule is documented, and says why and what else was weighed.
[contributing.md](contributing.md#docs) says what belongs here and how to keep
it.

## Index

| No.                                                                                  | Decision                                                                    |
| ------------------------------------------------------------------------------------ | --------------------------------------------------------------------------- |
| [3](#3-anything-else-goes-to-claude-agents)                                          | Anything else goes to `claude agents`                                       |
| [5](#5-pins-are-agent-views-pins-and-they-protect-sessions)                          | Pins are agent view's pins, and they protect sessions                       |
| [6](#6-safeguards-are-opt-in)                                                        | Safeguards are opt-in                                                       |
| [7](#7-interactive-sessions-are-opt-in-in-two-modes)                                 | Interactive sessions are opt-in, in two modes                               |
| [8](#8-a-ping-is-a-stop-and-a-resume-with-a-prompt)                                  | A ping is a stop and a resume with a prompt                                 |
| [9](#9-the-session-running-claudes-goes-last)                                        | The session running claudes goes last                                       |
| [10](#10-pause-saves-the-park-file-before-it-stops-anything)                         | Pause saves the park file before it stops anything                          |
| [11](#11-targets-match-exactly-then-by-prefix-then-by-part-of-a-name)                | Targets match exactly, then by prefix, then by part of a name               |
| [12](#12-a-sessions-version-comes-from-its-executable)                               | A session's version comes from its executable                               |
| [14](#14-every-claude-call-has-a-time-limit)                                         | Every `claude` call has a time limit                                        |
| [15](#15-stopping-an-interactive-session-kills-its-process-tree)                     | Stopping an interactive session kills its process tree                      |
| [16](#16-resume-commands-use-the-platforms-shell)                                    | Resume commands use the platform's shell                                    |
| [18](#18-settings-live-in-one-yaml-file-and-a-typo-stops-claudes)                    | Settings live in one YAML file, and a typo stops claudes                    |
| [19](#19-unfamiliar-claude-code-output-stops-writes)                                 | Unfamiliar Claude Code output stops writes                                  |
| [20](#20-past-sessions-come-from-their-transcripts)                                  | Past sessions come from their transcripts                                   |
| [22](#22-few-dependencies-and-our-own-plumbing)                                      | Few dependencies, and our own plumbing                                      |
| [23](#23-one-claudes-changes-sessions-at-a-time-and-exit-codes-say-why-one-stopped)  | One claudes changes sessions at a time, and exit codes say why one stopped  |
| [25](#25-claudes-reads-agent-teams-from-their-files-and-guards-their-leads)          | claudes reads agent teams from their files, and guards their leads          |
| [27](#27-session-gc-moves-to-the-trash-and-never-touches-a-session-in-use)           | session gc moves to the trash, and never touches a session in use           |
| [28](#28-session-triage-sorts-and-the-agent-judges)                                  | session triage sorts, and the agent judges                                  |
| [29](#29-claudes-is-a-tool-for-claude-code-and-nothing-else)                         | claudes is a tool for Claude Code, and nothing else                         |
| [30](#30-short-flags-mean-one-thing-and-safeguards-stay-long)                        | Short flags mean one thing, and safeguards stay long                        |
| [32](#32-session-search-scans-every-transcript-with-no-index)                        | session search scans every transcript, with no index                        |
| [33](#33-windows-replaces-a-file-with-posix-rename-semantics-first)                  | Windows replaces a file with POSIX rename semantics first                   |
| [34](#34-mcp-control-starts-read-only-and-never-prints-a-servers-secrets)            | MCP control starts read-only, and never prints a server's secrets           |
| [35](#35-session-search-masks-secrets-in-what-it-prints)                             | session search masks secrets in what it prints                              |
| [36](#36-claudes-records-what-it-trashes-and-restores-without-replacing)             | claudes records what it trashes, and restores without replacing             |
| [37](#37-each-claude-code-directory-is-an-account-and-every-command-covers-them-all) | Each Claude Code directory is an account, and every command covers them all |
| [38](#38-bulk-commands-handle-four-sessions-at-a-time-and-the-host-goes-alone)       | Bulk commands handle four sessions at a time, and the host goes alone       |
| [39](#39-a-move-removes-the-old-job-only-once-the-session-runs)                      | A move removes the old job only once the session runs                       |
| [40](#40-path-targets-list-by-directory-and-only-listing-commands-take-them)         | Path targets list by directory, and only listing commands take them         |
| [41](#41-sessions-move-between-machines-as-an-archive-with-paths-mapped-on-import)   | Sessions move between machines as an archive, with paths mapped on import   |

## 3. Anything else goes to `claude agents`

Anything that is not a claudes command runs `claude agents` with the same
arguments ([Commands](guide.md#commands)).

Why: claudes stands in for `claude agents`, so agent view's flags must keep
working through it. A new claudes command hides a `claude agents` argument of
the same name, and `claudes -- ARGS` gets around that.

Weighed: a `claudes agents` subcommand, one more word for the most common use.

## 5. Pins are agent view's pins, and they protect sessions

claudes shares agent view's `pins.json`, and bulk commands skip pinned sessions
([Safety](guide.md#safety)).

Why: with one pin list, a session pinned in agent view is protected in claudes
too, with nothing to keep in sync. `--pinned` takes them all at once, for a
reboot or an update that should leave nothing out.

Weighed: a pin list of claudes' own, which would drift from agent view's; and
naming every session to get past the pins.

## 6. Safeguards are opt-in

Waiting, confirming, and dry runs are flags, never defaults
([Common flags](guide.md#common-flags)). This covers the safeguards on commands
that change sessions; it does not rule out an interactive interface, such as the
terminal UI (uvw/claudes#5), which a user opens on purpose.

Why: claudes is an emergency tool, used when Claude Code has to restart now. A
safeguard that waits or asks by default slows down the case it exists for.

Weighed: waiting and confirming by default.

## 7. Interactive sessions are opt-in, in two modes

Bulk commands leave interactive sessions alone unless a flag says otherwise
([Interactive sessions](guide.md#interactive-sessions)).

Why: an interactive session belongs to a terminal claudes can't reach, and
stopping it by surprise loses the user's place.

Weighed: restarting interactive sessions by default, which ends work in a
terminal the user may be typing in.

## 8. A ping is a stop and a resume with a prompt

With `--ping`, a mid-turn session is parked, stopped, and resumed with a prompt,
and an idle one gets `claude respawn` ([Safety](guide.md#safety)).

Why: `respawn` cuts a mid-turn session's work short, and it comes back idle; the
prompt tells it to carry on. Resuming a session that still runs starts a copy,
so claudes waits for the process to go, and it parks first so a failed resume
loses nothing. `--wait` waits only for busy sessions: a waiting one needs a
person, and a shell task such as a dev server may never end.

Weighed: pinging every session, which wakes idle ones that had nothing to do;
and treating only `busy` as mid-turn, which restarts sessions mid-question and
kills their shell tasks unpinged.

## 9. The session running claudes goes last

The session claudes runs in goes after every other session and all the output,
and is never pinged ([Safety](guide.md#safety)).

Why: stopping it ends the command, so nothing after it would happen, including
the resume commands and failures the user needs. So an interactive host is
parked and its command printed, not resumed.

Weighed: leaving the host alone, which keeps it on an old Claude Code after a
bulk restart.

## 10. Pause saves the park file before it stops anything

`pause` records the sessions it will stop before it stops any of them
([Files](reference.md#files)).

Why: a crash or a reboot halfway through a pause must not lose the list. A stop
can take effect and still report an error, so a session whose stop failed leaves
the list only once it is seen still running.

Weighed: writing the file after the stops, which loses it on a crash.

## 11. Targets match exactly, then by prefix, then by part of a name

A command that changes sessions takes the first step that matches, and several
matches there are an error; `ls` and `where` list every match
([Naming sessions](guide.md#naming-sessions)).

Why: people remember names, and a unique fragment is enough to type. A short job
id prefix must keep working when a name happens to contain it. An ambiguous
fragment must never pick a session at random, and a mistyped `--skip` must not
leave its session unprotected, so a skip that matches nothing is an error.

Weighed: exact names only, tedious for long names; and fuzzy matching, which can
pick the wrong session. For `ls` and `where`, the stepwise rule would hide a
name that contains the word behind one that starts with it. Ids match only from
the start, and from four characters, because random hex matches short words: "2"
or "db" would otherwise pick a session by its id. Matching only running sessions
is out: a stopped session named "api" let "restart api" fall through to a
running "api-gw".

## 12. A session's version comes from its executable

A running session's Claude Code version comes from its executable's path, where
the native installer names the version, or else from the job's `cliVersion`.

Why: `claude agents --json` has no version, and `restart --outdated` needs one.
Claude Code keeps the old `cliVersion` after a respawn until the session takes a
turn, so a freshly restarted idle session looked outdated, and `--outdated`
would restart it again. An npm install runs as `node`, whose path names no
version, so it still relies on `cliVersion`.

Weighed: `cliVersion` alone, which restarts sessions already on the new version.

## 14. Every `claude` call has a time limit

Every `claude` call claudes waits on has a time limit, set in
`internal/claude/client.go`; the handoffs that give `claude` the terminal, such
as `attach`, have none.

Why: a hung call would otherwise hang claudes for good, between a stop and its
resume. A stop can be slow and still healthy, so it gets three minutes where a
listing gets one. A background session that `claude` starts can inherit its
output and never close it, and canceling the call does not end that wait. So
claudes stops reading five seconds after `claude` exits.

Weighed: no limits, which is how the hang happened; and one short limit for
every call, which would cut off a slow but healthy stop.

## 15. Stopping an interactive session kills its process tree

`stop` and `--interactive` end an interactive session and every process it
started ([Interactive sessions](guide.md#interactive-sessions)).

Why: Windows has no SIGTERM for console programs, and stopping only the
session's own process orphaned its shells and MCP servers. A reused PID must
never be killed. So claudes checks that the process is Claude Code, the native
binary or node running the npm package. It also checks that the process started
before the listing and no later than the session's `startedAt`, with two seconds
of slack. It signals a child only while its start time still matches. Measured,
an interactive session records `startedAt` about two seconds after its process
starts, and a background session runs in a spare process started minutes or
hours ahead. So the check refuses only a process that started after the session,
and never needs the gap to be small.

On Windows, Ctrl-Break stands in for SIGTERM. Measured against Claude Code
2.1.330, a session that gets it saves its last prompt and cost state and exits
within a second, while a kill writes nothing. Windows delivers it to every
process on the session's console, so claudes sends it only when the console
holds nothing but the session's own processes and the shell that started it,
which goes back to its prompt. A `cmd` running a batch file, such as npm's
`claude.cmd`, would instead ask whether to end the batch job, so that session
gets the kill. So does the session claudes runs in, since claudes shares its
console and would take Ctrl-Break for its own Ctrl-C. A helper, claudes started
again without a console, sends it, since claudes would lose its own output by
leaving its console. What is left after five seconds is killed.

Weighed: signaling the process group on macOS and Linux, which misses a child
that started a group of its own. On Windows, where claudes reads the command
line through `NtQueryInformationProcess`: reading it from the process's memory,
which needs more access, and asking WMI, which is slow to start. For the
Ctrl-Break: Ctrl-C, which Claude Code also saves its state on, but which never
reaches a process started in a new process group or one that turned Ctrl-C off;
and sending the event to one process group, which reaches only a group's leader,
while a shell starts claude in the shell's own group.

## 16. Resume commands use the platform's shell

Printed resume commands are POSIX shell on macOS and Linux, and PowerShell on
Windows ([Interactive sessions](guide.md#interactive-sessions)).

Why: Windows PowerShell 5.1 rejects `&&`, and cmd cannot change directories and
quote safely in one line. PowerShell reads curly single quotes as quotes, so a
directory name could otherwise end the string and add a command.

Weighed: printing both forms, which doubles the output for every session.

## 18. Settings live in one YAML file, and a typo stops claudes

An unknown key or a bad value in `config.yaml` stops every command but those
that help fix it ([Configuration](reference.md#configuration)).

Why: YAML is short to write by hand and reads the same on every platform. A typo
claudes ignored would leave a setting silently off, which is worse for an
emergency tool than refusing to run.

Weighed: TOML, which needs a second parser for little gain; environment
variables alone, which do not persist across shells; and ignoring unknown keys,
which hides typos.

## 19. Unfamiliar Claude Code output stops writes

A command that changes sessions or pins stops on values it does not recognize,
and an untested version only warns
([Compatibility](reference.md#compatibility)). A weekly workflow runs
`claudes doctor --cli-only --strict` and `TestLiveClaude` against the newest
Claude Code.

Why: claudes decides whom to ping and how to stop a session from these values.
An unknown status read as idle would restart a session mid-turn without a ping.
A version number cannot tell whether a release changed them, so the checks look
at the data, and the version only prompts a look. The tests' fakes encode the
authors' model of the formats, so only real output shows a change. A background
job starts without a login and waits for one, so the weekly check needs no API
key, but it never takes a turn, so it has no `cliVersion`.

Weighed: refusing every untested version, which blocks claudes after each Claude
Code update, almost always for nothing; warning without stopping, which lets a
changed status cut work short; and checking only in `claudes doctor`, which
nobody runs before a bulk restart. For the weekly check: a `claudes doctor`
option that starts a job, a flag users never need; and the full
`claudes doctor --strict`, which fails on the missing `cliVersion`.

## 20. Past sessions come from their transcripts

`claudes session` reads past sessions from their transcripts and never changes
one, and `session mv` copies a session rather than moving it
([Past sessions](guide.md#past-sessions)).

Why: `claude agents --json` knows only running and finished background sessions.
Claude Code writes the title and the last prompt again every few turns, so both
ends of a file name the session. claudes reads the first 64 KB and the last 256
KB, which lists 50 sessions in about 12 ms with no index. Counting what a
session did needs every line, and a session over 2 MB is not trivial anyway:
reading the 170 transcripts under 2 MB here adds about a second.

A copy keeps the session resumable from its old directory if anything goes
wrong, and a running session keeps writing to its old transcript anyway.
`claude --bg --resume` wakes an existing job in the directory it started in, so
`mv` removes a stopped job and keeps its saved options. A live check removed the
job and ran the same command from the new directory: it resumed the session
under the same id, continued the copy's transcript, and saved the options
passed. Passing options to a job that still exists starts a copy instead. Claude
Code writes `respawnFlags` for every job, if only as `[]`, so a missing key
means the format changed, and `mv` keeps that job rather than lose options such
as `--model`.

Weighed: reading each transcript in full, hundreds of megabytes to list
sessions; moving the transcript, which loses the session if the new directory is
wrong; rewriting the directory inside the transcript, which `claude --resume`
does not need; and keeping the job, which left `session resume --bg` refusing
the session until `claudes gc` removed the job and its options.

## 22. Few dependencies, and our own plumbing

claudes keeps its modules few, and keeps atomic writes, the lock directory,
platform directories, shell quoting, and process checks in `internal/`.

Why: each must match what Claude Code does byte for byte, such as the
`pins.json.lock` directory proper-lockfile makes, or is a few dozen lines. The
packages that cover them behave differently, such as a lock file in place of a
lock directory, or are archived. Every module is under a license
`hack/notices.go` allows.

Weighed: `google/renameio` and `natefinch/atomic` for writes, `gofrs/flock` for
locks, `adrg/xdg` for directories, `kballard/go-shellquote` for quoting, and
`hashicorp/go-version`, whose MPL license is outside the allowed ones.

## 23. One claudes changes sessions at a time, and exit codes say why one stopped

Commands that change sessions hold one lock for the whole run, a second run
fails at once with exit 5, and each kind of failure has its own exit code
([Safety](guide.md#safety), [Exit codes](reference.md#exit-codes)).

Why: two restarts at once could stop the same session twice, and a resume racing
a pause could start a copy. claudes is an emergency tool, so failing at once
beats waiting quietly behind another run. A suspended claudes, such as on a
closed laptop lid, stops refreshing its lock, so the lock names its holder and
breaks only once that claudes has ended. An agent that runs claudes needs to
tell "try another name" from "nothing changed" without parsing English.

Weighed: a lock per session, which still lets two runs plan against each other's
half-done work; a lock judged by its age alone, which a suspend breaks; waiting
for the lock, which hides a stuck run; and one failure code, which is what
claudes had.

## 25. claudes reads agent teams from their files, and guards their leads

claudes reads agent teams from the team configs and task lists Claude Code
documents, bulk commands hold back a lead whose teammates are at work, and
`gc --teams` removes what Claude Code leaves behind
([Agent teams](guide.md#agent-teams)).

Why: stopping a lead stops its in-process teammates, which Claude Code cannot
resume, and `claude agents` lists only the lead, so nothing else shows the loss
coming. In a live test, a restarted lead's two teammates died mid-task, and the
pinged lead started new ones from scratch. Claude Code keeps a team directory
for every session once teams are on, and leaves them behind.

Weighed: refusing to restart a lead at all, which blocks the emergency use;
reading the undocumented `inFlight` field of a job's `state.json`, which the
team config makes unnecessary; and leaving team directories to Claude Code,
which kept them for weeks here.

## 27. session gc moves to the trash, and never touches a session in use

`session gc` moves past sessions to the system trash, as `gc --teams` and
`session mv --rm` do, and never removes one in use
([Past sessions](guide.md#past-sessions)).

Why: a transcript is the only record of a session's work, so a mistaken removal
must be recoverable; `claudes gc` only drops a job from agent view's list. Empty
sessions, superseded copies, and orphaned directories hold nothing to resume, so
they are safe defaults. Claude Code adds and renames record types often, so a
type claudes has not seen keeps a session out of the empty default. A missing
directory can be a detached disk, and age says nothing about value, so those
wait for a flag. So does `--trivial`: a one-prompt answer can be worth keeping,
though one with no tool call holds only what the model already knew. Which
one-prompt sessions with tool calls to keep takes reading the prompt, so claudes
leaves that to the user or their agent (decision 28). `--headless` is the
exception: a session whose records name only an `sdk-` entry point was run by a
program, with `claude -p` or the Agent SDK, and its answer went to that program,
so the transcript is a copy of output already delivered. One that edited a file,
or got a second prompt, is real work and stays. A session that changed in the
last day may be starting, before its transcript says what it is.

`--junk` names the kinds that hold nothing to resume, since typing five flags is
the common case. It leaves out `--gone`, `--older-than`, and `--sidecars`, which
need the judgment above, so a habit of `--junk` never trashes the sessions of an
unplugged disk. Without flags, `session gc` says what `--junk` would add rather
than asking, so the plain command still acts and scripts still run.

`--sidecars` trims instead. A test resumed sessions with each part of the
sidecar moved away: both kept their context, since the transcript keeps a
preview of each saved output and each subagent's answer. Without `tool-results`,
reading a saved output again fails; without `subagents`, continuing a past
subagent fails. Subagents held 1.3 GB against 227 MB of saved outputs here, so
they go too, but only for sessions old enough that nobody continues their
subagents.

Weighed: deleting outright with a `--dry-run` preview, as `gc` does, which
cannot undo a mistake; previewing by default with `--yes` to act, against
decision 6; and a trash directory of claudes' own, which the system's tools
cannot list or restore from.

## 28. session triage sorts, and the agent judges

`session triage` sorts past sessions from facts it can count, changes nothing,
and leaves its review group to whoever runs it
([Past sessions](guide.md#past-sessions)).

Why: the same shape fits a commit message written once and a pull request review
whose findings live nowhere else, and only reading the prompt tells them apart.
An agent the user already runs can read it, so claudes stays offline and
deterministic and sends no transcript text anywhere new. The agent skill tells
that agent how to judge, and to ask before removing any. Above 20 tool calls, a
one-prompt session did enough work to keep.

Weighed: `session triage --agent`, which would run `claude -p` with a schema to
fill in the verdicts, at the cost of a model call, a time limit (decision 14),
and transcript text in a new process; and heuristics on the prompt's words,
which would remove the review that looked like a lookup.

## 29. claudes is a tool for Claude Code, and nothing else

claudes manages Claude Code's sessions, one job per command, and neither
orchestrates agents nor supports other coding agents
([Goals and non-goals](../README.md#goals-and-non-goals)).

Why: claudes reads interfaces Claude Code does not promise to keep (decision
19), and every write depends on checks made for that output. Each other agent
would need its own readers, checks, and test fakes, making claudes many tools in
one. Orchestration is a product of its own, and Claude Code already has agent
teams and agent view for it. Staying small keeps claudes safe to run against
live work, the job it exists for.

Weighed: an adapter layer that would let claudes drive other agents' sessions;
and scheduling or chaining sessions, such as starting one when another finishes,
which is orchestration under another name.

## 30. Short flags mean one thing, and safeguards stay long

Each one-letter flag keeps one meaning across the commands it applies to, and a
flag that overrides a safeguard, such as `--force` or `--interactive`, has none.
`-o` (`--output`) names where a command's output goes: the format (`text`,
`json`, or `yaml`) on commands that print in several formats, and the archive
file on `session export`, which prints no format.
`TestEachShortFlagMeansOneThingEverywhere` enforces both rules by the long name
each letter stands for.

Why: claudes is typed in a hurry, after an update or before a reboot, so common
flags should be short. A letter that changes meaning between commands turns
muscle memory into a mistake. Where the output goes is one meaning, whether that
is a format or a file, so `-o` fits both. An override is the one flag whose
typing should take a moment.

Weighed: a short form for every flag, which runs out of letters on flags almost
nobody types; `-f` for `--force`, as many tools do, which clashes with
`logs -f`; and another letter for export's archive, which spends a letter on one
command.

## 32. session search scans every transcript, with no index

`session search` reads every transcript on each run and keeps nothing between
runs ([Searching past sessions](guide.md#searching-past-sessions)).

Why: a scan is fast enough. It looks for the words in the raw bytes before it
parses a line, and skips records by their `"type"` key, so most lines are never
parsed. On a 16-core computer with 310 transcripts taking 2.3 GB, a warm search
that matches nothing takes 0.35 to 0.5 s, about as long as ripgrep takes to find
nothing in the same files, and a common word takes 0.7 to 0.8 s. A scan is never
stale, needs no storage, and adds no dependency. An index would have to follow
transcripts that Claude Code writes, moves, and compacts while sessions run.

Weighed: an SQLite full-text index, which answers in milliseconds but needs a
dependency, a rebuild after every change, and a way to notice what changed; an
index of claudes' own, with the same upkeep; and parsing every user and
assistant record, which takes three times as long. An index stays possible if
transcripts outgrow the scan.

## 33. Windows replaces a file with POSIX rename semantics first

On Windows, an atomic write renames with POSIX semantics first, and falls back
to a plain rename on any error (`internal/files`).

Why: agent view reads `pins.json` while claudes writes it, and a plain rename
waits until agent view closes the file. A POSIX rename replaces a file other
processes hold open, if each opened it with delete sharing, as Node and Bun,
which run Claude Code, do. It needs Windows 10 1607 or later and a file system
that has it, such as NTFS, and the errors from those that lack it vary, so any
error falls back. Readers still see the old file or the new one.
`os.Root.Rename` makes both attempts, so claudes owns no `FILE_RENAME_INFO`
code.

Weighed: POSIX semantics alone, which fail where the file system lacks them;
calling `SetFileInformationByHandle` with `FILE_RENAME_INFO` by hand, the same
two attempts in unsafe code claudes would own; and
`FILE_RENAME_FLAG_IGNORE_READONLY_ATTRIBUTE`, which would overwrite a file the
owner made read-only and needs Windows 10 1809.

## 34. MCP control starts read-only, and never prints a server's secrets

`mcp ls` and `mcp profiles` only read, and never print a server's command,
arguments, environment, headers, or URL ([MCP servers](guide.md#mcp-servers)).

Why: deciding which servers a session loads is one of the jobs around running
Claude Code sessions, the README's first goal. Claude Code spreads the answer
over `~/.claude.json`, settings files, `.mcp.json` files, and plugins, so
reading alone is useful. It comes first because writing `~/.claude.json` while
Claude Code runs needs tests against a live Claude Code. Server entries carry
tokens in their arguments, environment, headers, and URLs, and a listing ends up
in terminals, logs, and agent transcripts. A profile lists the servers that stay
on: an on-list says what a kind of work needs, and a new server stays off in
every profile until someone adds it.

Weighed: printing the command or URL with secrets masked, which still leaks
tokens claudes cannot recognize, such as one inside a path; an off-list per
profile, which would let every new server in; and building `mcp on`, `mcp off`,
and launch profiles at once, before live tests show how Claude Code picks up a
change while it runs.

## 35. session search masks secrets in what it prints

`session search` masks token-shaped text in what it prints, and `--no-redact`
turns that off ([Searching past sessions](guide.md#searching-past-sessions)).

Why: what search prints lands in terminals, logs, and agent transcripts, and the
agent skill tells agents to run it. `--ran curl` would otherwise copy an
`Authorization: Bearer` header or an `export TOKEN=` line into a new transcript.
`mcp ls` prints only names (decision 34), but search exists to print what was
said, so it masks the secrets it can recognize. Masking changes only output and
never stops a command, so it is on by default, unlike the safeguards of
decision 6. Each field is masked in full before its snippet is cut, so a secret
the cut splits is still found. A rule runs only on text that holds its hint,
such as `://` or `key`, and only for the few records a session keeps as its
best. A search in which every record matches and holds those hints takes about
2% longer.

Weighed: printing text as it is, which copies secrets into transcripts; masking
only with a flag, which agents would not pass; masking only the snippet after
the cut, which misses a secret whose start the cut drops; and a generic
high-entropy rule, which would also mask git hashes and UUIDs. A secret of a
shape the rules do not know still prints.

## 36. claudes records what it trashes, and restores without replacing

claudes records each file it moves to the trash, and `session restore` puts a
session's files back from that record, refusing outright when any file's place
is taken or the file has left the trash
([Restoring past sessions](guide.md#restoring-past-sessions)).

Why: decision 27 sends removals to the trash so a mistake can be undone, but on
macOS that undo was guesswork. Finder cannot put back what another program
trashed, the Trash holds numbered copies of UUID-named files, and one session
comes from four directories. Linux uses the same record rather than its
`.trashinfo` files, so every platform that says where a file went takes one code
path. `gc --teams` and `session mv --rm` record too, since a team directory or
an original transcript is as hard to find in the Trash. A taken path may hold
newer work, so restore never replaces a file, and it checks every file before it
moves any, so a refusal leaves nothing half restored. The record keeps the
`moves.json` entries `session gc` drops, so a moved session still resumes where
it moved. Restore is its own command because it lists without a target, writes
where `gc` deletes, and shares none of `session gc`'s flags.

Weighed: `session gc --restore`, as first proposed, a flag that would turn off
every other `session gc` flag and hide what `gc --teams` and `session mv --rm`
trashed; reading `.trashinfo` on Linux and searching the Recycle Bin's `$I`
files on Windows, which are two more code paths; restoring what it can when a
file is missing or a path is taken, which leaves a session half back; and a
trash directory of claudes' own, which decision 27 turned down.

## 37. Each Claude Code directory is an account, and every command covers them all

claudes manages every Claude Code directory it finds as an account: its own,
cswap's profiles when `cswap` is on `PATH`, and the directories `config.yaml`
adds. Every command that lists or acts on sessions covers them all, and
`--account` narrows it to one ([Accounts](guide.md#accounts)).

Why: people who run several Claude accounts side by side, with cswap or by
setting `CLAUDE_CONFIG_DIR` themselves, have background sessions in several
directories. A claudes that reads one of them makes `restart --outdated` miss
every other account's sessions after an update. Each account keeps its own jobs,
pins, daemon, and login, so each `claude` call runs with the session's own
account in `CLAUDE_CONFIG_DIR`. `~/.claude` runs with the variable unset, since
Claude Code names its keychain entry after the variable's exact value. claudes
reads cswap's `sequence.json` and profiles rather than running `cswap`, which
starts Python and asks for each account's usage, an endpoint cswap rate-limits.
Only `doctor` runs `cswap list --json`, to check what claudes read. A profile
counts only when it names a current account and holds Claude Code's files, so a
stale one cannot add an account that no longer logs in. `--account` resolves a
name in cswap's order, a number, then an alias, then an email, so the same words
work in both tools. With one account, the output does not change.

Weighed: running `cswap list --json` for every command, which is slow and spends
cswap's rate limit; a `--all-accounts` flag with one account by default, which
would leave a bulk restart missing sessions unless the user remembered it; and
setting `CLAUDE_CONFIG_DIR` to `~/.claude` for that account, which Claude Code
treats as another login.

## 38. Bulk commands handle four sessions at a time, and the host goes alone

`restart`, `pause`, `resume`, and `ping` handle up to four sessions at a time,
and `--parallel` or `restart.parallel` changes it
([Sessions at once](guide.md#sessions-at-once)). The session running claudes
goes last, alone, once every other session has finished. The first Ctrl-C lets
the sessions in flight finish and starts no more.

Why: each session takes about 1.7 s, mostly waiting for its stop to land. One at
a time, a `restart --outdated` across 20 sessions takes about 35 s. Each respawn
starts `claude` and its MCP servers, so 20 at once spikes CPU and memory and
sends a burst of logins to the keychain. Four keeps most of the speedup at a
bounded load. The host goes alone because stopping it ends claudes, so every
other session's report line, resume command, and park write must come first. A
session cannot be safely stopped halfway, so a Ctrl-C lets those in flight
finish and lists the rest untouched. Waits share each account's `claude agents`
listing, so four sessions in flight list it once per poll. Progress and the
report keep the plan's order however the sessions finish.

Weighed: every session at once, which brings the load above; one at a time,
which `--parallel 1` keeps; and printing each line as its session finishes,
which scrambles the plan's order and the report's.

## 39. A move removes the old job only once the session runs

`hop` and `restart --to` stop a running session under its own account, resume it
under another, and then remove its old job
([Moving sessions](guide.md#moving-sessions)).

Why: each account keeps its own jobs, daemon, and login, so a background session
cannot change account in place. It has to stop under one and start a job under
the other, with the old job's name, options, and pin. The session is parked
under the new account before it stops, so a crash or a failed resume leaves it
for `claudes resume`, which finishes the move. The old job goes only once the
session runs under the new account. Kept, `claude --bg --resume` in the old
account would wake a second copy; removed first, a failed resume would leave the
session with no job anywhere. hop takes the account last and refuses one it
cannot find, since a forgotten account would otherwise read as one more session
to restart. claudes checks before it stops anything that the new account holds
the transcript, since `claude` there could not resume the session otherwise.

Weighed: copying the job's directory into the new account, which writes Claude
Code's internal files where every other change goes through `claude`; removing
the old job before the resume, which loses its options when the resume fails;
and moving only stopped sessions, through `session resume --account`, which
leaves the user to stop each one and carry over its options and pin by hand.

## 40. Path targets list by directory, and only listing commands take them

A target that starts with `.`, `~`, or `/` is a path. `ls`, `where`, and the
`session` commands `ls`, `du`, and `where` list the sessions run in that
directory or below it, as `--in` does, and every other command refuses a path
([Naming sessions](guide.md#naming-sessions)).

Why: `claudes ls .` answers which sessions run in this repository, which no
listing of running sessions could. Matching below the directory keeps one rule
for path targets and `--in`, and lists a monorepo's packages under its root.
Telling a path by its first character keeps `api.v2` a name, and a session name
rarely starts with `.`, `~`, or `/`. A command that changes sessions refuses a
path, since `stop .` would reach every session in a tree on one stray character.
Listing first and naming what it shows keeps that a deliberate step. claudes
filters the sessions it already lists rather than asking `claude agents --cwd`,
which lists only background sessions of one account. The filter covers
interactive and past sessions, and every account, in one code path, with the
same resolving of `~`, `.`, and links.

Weighed: `.` meaning exactly the directory, which misses sessions in a
subdirectory and differs from `--in`; telling a path by whether it exists on
disk, which turns a name into a path when a directory of that name sits nearby;
path targets or `--in` on the commands that change sessions, which a typo turns
into a bulk action; `claude agents --cwd`, which needs Claude Code 2.1.353 and
leaves interactive sessions out; and giving `ls` the other `session ls` filters,
`--since`, `--running`, and `--stopped`, which add little to a list of running
sessions.

## 41. Sessions move between machines as an archive, with paths mapped on import

`session export` writes a session to a zip archive with a manifest, and
`session import` unpacks it on another machine with its paths mapped
([Moving sessions between machines](guide.md#moving-sessions-between-machines),
[Session archives](reference.md#session-archives)).

Why: nothing in Claude Code moves a session between machines. `--teleport` only
pulls web sessions down, and `/export` writes text, not a session to resume. A
transcript names absolute paths, so on another machine, user, or OS, its
directory and its tool calls point nowhere. claudes rewrites only what Claude
Code reads as a path: each record's `cwd`, the path keys of tool calls' input,
and the files file history tracks, so the session resumes in the new directory
and `/rewind` finds its backups. Message text and tool output keep the old
paths, since they record what was said and seen, and the first prompt of
`import --resume` says which paths changed. The repository's top directory goes
to the clone the user names or claudes finds by its remote, the old home to the
new one, then each `--map`, and the longest old path wins, so a repository under
the home maps by the repository. Import writes a new transcript through the same
staged copy as `session mv`, and never edits an existing one
([decision 20](#20-past-sessions-come-from-their-transcripts)).

An archive comes from elsewhere, so `import` refuses links, absolute names,
names that climb out with `..`, and names `export` never writes, and refuses a
format it does not know rather than guess at one. A session id already here is
refused, since two transcripts of one id would read as copies of one session.
The archive holds whatever the session saw, so export warns about secrets rather
than filtering them, which no filter does reliably. `--handoff` asks the session
itself in a fork that `--no-session-persistence` never saves, so the original
stays as it was and no stray session is left. It costs a model call, so it is
opt-in.

Weighed: rewriting every string that looks like a path, which would change what
the user and Claude said; leaving paths as they were, which resumes in the old
directory or not at all; a tar archive, which Windows opens less readily; and
asking the session for a handoff note by default, which spends a model call on
every export.
