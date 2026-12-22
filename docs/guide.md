# Using Claudes

How Claudes names and handles sessions, what each kind of command does, and how
it keeps work from being lost. The [README](../README.md#commands) lists every
command; `claudes COMMAND --help` describes each one's flags.

## Words Claudes uses

- **Background session (`bg`):** one started with `claude --bg`. It has a job
  id, and agent view can stop, respawn, and remove it.
- **Interactive session (`tty`):** Claude Code running in a terminal. Claudes
  leaves these alone unless you ask, since stopping one ends that terminal's
  session.
- **Mid-turn:** a session that is `busy`, `waiting` on a question, or running a
  `shell` task. Stopping it drops that work, so `--ping` resumes it with a
  prompt instead. `--ping` also prompts a session that leads an agent team with
  teammates at work, so it can start them again.
- **Pin:** agent view's Ctrl+T. Bulk commands skip pinned sessions.
- **Park:** Claudes' record of a session it stopped and means to bring back, in
  `parked.json`. `claudes resume` reads it.
- **Target:** how you name a session: its name, job id, session id, or short id
  (the first eight characters of the session id). See
  [Naming sessions](#naming-sessions).
- **Account:** a Claude Code directory, such as `~/.claude` or a profile of
  cswap's, with its own login, sessions, and pins. See [Accounts](#accounts).

## Commands

`claudes` with no command, or with arguments that are not a Claudes command,
runs `claude agents` with those arguments. So a mistyped command, such as
`claudes lst`, opens agent view rather than failing. `claudes -- ARGS` always
passes through, even when ARGS starts with a Claudes command name, so a script
stays correct if Claudes adds a command of the same name. In PowerShell with
`claudes init` loaded, quote it as `claudes '--' ARGS`: a PowerShell function
never receives a bare `--`. `claudes COMMAND --help` describes each command and
its flags.

Some commands answer to a second name: `list` for `ls`, `respawn` for `restart`,
`tell` for `ping`, `up` for `resume`, `down` for `pause`, `kill` for `stop`,
`log` for `logs`, `info` for `session show`, and `teams` for `team`. `team`
alone runs `team ls`. `restart --all` is `restart --pinned`, as in
`claude respawn --all`.

### Listing sessions

`claudes ls` lists the running sessions, and `-a` adds finished background ones.
Its `AGENTS` column shows the agents a session runs: `lead+2` when it leads an
agent team with two teammates at work, `3` when three of its subagents run now,
and `lead+2, 3` for both. `-` means neither. `--wide` adds four columns:

- `SHELLS`: the background shells and monitors it runs now.
- `TOKENS`: agent view's running total of the tokens the session has used, such
  as `1.4M`. It keeps growing over the session's life, so it is not the size of
  the context.
- `PRS`: the pull requests the session opened.
- `DOING`: agent view's one-line status of what the session is doing. It comes
  last, after `NAME`, and is cut to fit the terminal, or to 50 characters when
  the output goes elsewhere, so it never wraps.

`claudes ls .` lists the sessions run in the current directory or below it, and
`--in DIR` (`-i`) narrows the list to DIR and below it; see
[Naming sessions](#naming-sessions).

A long `DIR` or `NAME` is shortened to fit too, as
[Table widths](reference.md#table-widths) describes, and `output.dirs` picks how
a directory is shortened.

The subagent count and the `--wide` columns come from the job's `state.json` in
`~/.claude/jobs`, which is not a stable Claude Code interface. Interactive
sessions have no job, so they show `-`, as does a field Claude Code stops
writing. A session with no process runs no subagents or shells, whatever its
`state.json` lists.

### Sending a message

`claudes ping NAME -m "MSG"` sends a background session a message as its next
prompt. Claude Code has no command for messaging a running session, so Claudes
stops it and resumes it with the message, which cuts off a turn in progress. A
stopped session is resumed with it. Without `-m`, `ping` sends "Pick up where
you left off.".

Every argument to `ping` is a target. One that names no session stops `ping`
before it pings any, so a message typed without `-m` pings nothing. A message
that starts with `-` is refused, since `claude` would read it as an option.

`restart --ping`, `hop --ping`, and `resume --ping` send "Claude Code was
restarted while you were working. Pick up where you left off." to the sessions
that were mid-turn. `resume --ping` also sends it to every session you name that
wasn't paused. `--ping-text` changes the text for one run, and `ping.text` in
[Configuration](reference.md#configuration) changes both messages for good.

### Taking finished sessions off the list

`claudes gc` takes background sessions last active over 7 days ago off agent
view's list, through `claude rm`. `--older-than` changes the 7 days. Pinned
sessions stay unless you add `--pinned`, and paused ones always stay unless you
name them.

`claude rm` keeps each conversation, so `claudes session resume` still finds it.
It also deletes the session's worktree when that is safe, and a session cannot
resume in a directory that is gone. Copy it to another one first, with
`claudes session mv NAME DIR`.

After its removals, `gc` lists the sessions again. It reports a job still listed
as a failure, with what `claude rm` printed, such as the `--discard-unpushed` or
`--force-remove-worktree` value it asks for.

### Common flags

| Flag                      | Commands                                                           | Effect                                                                                                        |
| ------------------------- | ------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------- |
| `-n`, `--dry-run`         | `restart`, `pause`, `resume`, `gc`, `session gc`                   | Show the plan and change nothing                                                                              |
| `-c`, `--confirm`         | `restart`, `pause`, `resume`, `gc`, `session gc`                   | Ask y/N before changing anything                                                                              |
| `-s`, `--skip NAME`       | `restart`, `pause`, `resume`                                       | Leave out a session, matched like a target                                                                    |
| `-w`, `--wait`            | `restart`, `pause`                                                 | Wait for busy sessions to go idle first                                                                       |
| `--timeout AGE`           | `restart`, `pause`                                                 | With `--wait`, give up after this long; 30m by default                                                        |
| `-p`, `--ping`            | `restart`, `resume`                                                | Prompt sessions that were mid-turn, so they carry on; on `resume`, also the ones you name that weren't paused |
| `--ping-text TEXT`        | `restart`, `resume`                                                | The prompt to send; implies `--ping`                                                                          |
| `--interactive`           | `restart`, `pause`                                                 | Also stop interactive sessions, and print their resume commands                                               |
| `--interactive-bg`        | `restart`, `resume`                                                | Resume interactive sessions in the background, not print commands                                             |
| `-u`, `--outdated`        | `restart`                                                          | Only sessions on an older Claude Code                                                                         |
| `--pinned`                | `restart`, `pause`, `gc`                                           | Without targets, take pinned sessions too                                                                     |
| `--forget`                | `resume`                                                           | Drop the named sessions from the park list                                                                    |
| `-j`, `--parallel N`      | `restart`, `pause`, `resume`, `ping`                               | Handle up to N sessions at a time; 4 by default                                                               |
| `-x`, `--wide`            | `ls`, `session ls`                                                 | Add columns: see [Listing sessions](#listing-sessions)                                                        |
| `-i`, `--in DIR`          | `ls`, `where`, `session ls`, `du`, `search`, `triage`              | Only sessions run in DIR or below it                                                                          |
| `--older-than AGE`        | `gc`                                                               | Without targets, only sessions finished over AGE ago; 7d                                                      |
| `--force`                 | `restart`, `pause`, `resume`, `ping`, `stop`, `gc`, `pin`, `unpin` | Act although a compatibility check failed                                                                     |
| `-A`, `--account ACCOUNT` | every command that lists or acts on sessions                       | Only that account's sessions; `--as` too; see [Accounts](#accounts)                                           |
| `-o`, `--output`          | the commands in [Output](reference.md#output)                      | Print `text`, `json`, or `yaml`                                                                               |
| `-v`, `--verbose`         | every command                                                      | Log each `claude` call and step to stderr                                                                     |
| `--color WHEN`            | every command                                                      | Color `always`, `never`, or `auto`: [Colors](reference.md#colors)                                             |

`hop` takes the flags of `restart` except `--outdated`, `--pinned`, `--all`, and
`--to`. `restart --to ACCOUNT` moves the named sessions to ACCOUNT, as `hop`
does; see [Moving sessions](#moving-sessions). `session gc` takes `--older-than`
too, but there it has no default and picks sessions idle that long.
`session restore` takes `--dry-run` and `--confirm` too, and `session import`
takes `--dry-run`. `session mv`, `session export`, `session import`, and
`session resume --bg` take a `--force` of their own, which `--help` describes.
`--older-than` and `--since` take days, such as `7d`, as well as `12h` or `30m`.
They also take a calendar word, in any letter case, which stands for the local
midnight that starts it: `today`, `yesterday`, `week` (the Monday of this week),
or `month` (the 1st of this month). So `session ls -l today` lists the sessions
active since midnight, and `session gc --older-than month` takes the sessions
last active before this month began. `--since all` sets no limit. `--timeout`
and `wait.timeout` take `30m` or `1h30m`, not days.

`config.yaml` sets the defaults of some flags, such as `restart.ping` for
`--ping` and `ls.all` for `-a`, and the flag still wins for one run, as in
`--ping=false` or `--since all`. [Configuration](reference.md#configuration)
lists them. Safeguards get no default, and neither do `--interactive` and
`--pinned`, which widen what a bulk command picks.

### Sessions at once

`restart`, `hop`, `pause`, `resume`, and `ping` handle up to four sessions at a
time. `--parallel N` changes that for one run, and `restart.parallel` in
[Configuration](reference.md#configuration) changes the default for all of them.
`--parallel 1` handles them one after another. Each restart starts a `claude`
process and its MCP servers, so four keeps the load bounded.

Progress lines and the report keep the plan's order, however the sessions
finish, so a slow session holds back the lines after it. The session running
Claudes goes last, alone, once every other session has finished.

## Naming sessions

A target names a session by its name, job id, session id, or short id.

Commands that change something need each target to name one session. An exact
match wins, then the start of a name or id, then part of a name; the last two
ignore case. The start of an id needs at least four characters. A target that
matches several sessions in the same step is an error that lists them. A target
that names a session of the wrong kind or state, such as a stopped one for
`stop`, is refused with exit 4.

Commands that only look, `ls` and `where` and their `session` versions, list
every session a target fits: `ls plan` lists every session with `plan` in its
name. A target with `*`, `?`, or `[` is a pattern over whole names and ids,
ignoring case, so `ls 'plan*'` lists only names that start with `plan`. `ls`,
`session ls`, and `team ls` show what their targets match and exit 0, and note a
target that matches nothing on stderr, while `where` fails on one with exit 2,
so `cd "$(claudes where NAME)"` notices a typo.

A target that starts with `.`, `~`, or `/` is a path, as is one that starts with
a drive or `\` on Windows. In `ls`, `where`, `session ls`, `session du`, and
`session where`, a path picks the sessions run in that directory or below it, as
`--in` does: `claudes ls .` lists those run here, and `ls ~/src/api` those under
`~/src/api`. A name such as `api.v2` still matches by name. Directories compare
after resolving `~`, `.`, and links, so a link to a directory lists the sessions
run in it. Each path and other target adds sessions, and `--in` narrows them
all: `ls ./api docs` lists both, and `ls api -i ~/src` only the api sessions
under `~/src`. A path that matches nothing is noted or fails as any other target
does. Every other command refuses a path with exit 4, so `stop .` never reaches
a whole directory tree. List the directory first, and name the sessions it
shows.

Sessions reuse names over time. In `session show`, `resume`, `mv`, `export`, and
`where --one`, and in `cd` and `mcp ls`, a name picks the newest session that
has it. To export an older one, use its id.

## Safety

Claudes acts on live work, so it takes care not to lose any:

1. **Pins protect sessions.** Pins are agent view's own (Ctrl+T, stored in
   `~/.claude/jobs/pins.json`). Bulk `restart`, `pause`, and `gc` skip pinned
   sessions; add `--pinned` to take them all. Named sessions replace the bulk
   selection, so to include one pinned session, name it and every other session
   you want.
2. **Mid-turn work isn't dropped silently.** A session that is busy, waiting on
   a question, or running a shell task comes back idle after a restart. `--ping`
   stops it and resumes it with a prompt instead, and `--wait` waits for busy
   ones first.
3. **Nothing is stopped that can't come back.** Before stopping a session it
   will resume, Claudes parks it, waits for its process to end, then resumes it.
   If the resume fails, the session stays parked for `claudes resume`. `pause`,
   `ping`, and a restart that resumes a session leave it running when its
   directory is gone, since it could not come back. `stop` stops it anyway.
4. **A resumed session keeps its settings.** Claude Code wakes a background
   session with the options it started with, such as `--model` and
   `--permission-mode`, so a ping, a restart, or `resume` keeps them.
5. **Restarts are checked.** After a restart, Claudes checks that each respawned
   session is running again.
6. **Its own session goes last.** The session running Claudes is handled alone,
   after every other session has finished and everything else is printed,
   because stopping it ends the command.
7. **Agent teams stay intact.** Stopping a session that leads an agent team also
   stops its teammates, and in-process teammates cannot be resumed. So bulk
   `restart` and `pause` leave such a lead alone. Named, with every other
   session you want, it goes ahead: the plan, `stop`, and `ping` name the
   teammates that stop with it, and a pinged lead can start them again. Check
   the `AGENTS` column of `claudes ls` before you `stop` or `ping` one.
8. **Ctrl-C is graceful.** The first one lets the sessions in hand finish,
   starts no more, and lists the rest, untouched. A second one ends Claudes at
   once. On macOS and Linux, SIGTERM and SIGHUP do the same, so a tool's timeout
   or a closed terminal still gets the report.
9. **Unfamiliar data stops it.** See
   [Compatibility](reference.md#compatibility).
10. **One Claudes changes sessions at a time.** Commands that stop, start,
    remove, or pin sessions take a lock, `run.lock` in Claudes' state directory,
    so two runs cannot stop the same session twice. A second one stops before it
    changes anything; `--dry-run` and the commands that only look never wait.
    The lock names the Claudes that holds it, so one that was suspended, such as
    on a closed laptop lid, keeps it. A Claudes that crashed frees it within 30
    seconds.
11. **Your sessions stay yours.** Claudes itself goes online only for
    `claudes upgrade`. What a session holds goes only to your own Claude, when
    you ask for it with `--handoff`, a ping, or a resume.

### Interactive sessions

Bulk commands leave interactive sessions (Claude Code in a terminal) alone and
print the command that resumes each one, in POSIX shell syntax on macOS and
Linux and PowerShell syntax on Windows. `--interactive` stops them, parks them,
and prints their resume commands, and `--interactive-bg` resumes them in the
background instead. `ping` and `pin` take background sessions only.

`stop` and `--interactive` end an interactive session with SIGTERM, then SIGKILL
after ten seconds, and then do the same to any process it started that outlived
it, such as a shell or an MCP server. Windows has no SIGTERM for console
programs, so there the session gets Ctrl-Break, which lets Claude Code save its
state, when nothing but the shell that started it shares its console. Whatever
is left after five seconds is killed. A parked interactive session stays parked
until it is seen running, so `claudes resume` prints its command until then;
`claudes resume --forget NAME` drops it.

## Past sessions

`claudes session` reads the transcripts Claude Code keeps under
`~/.claude/projects`, so it finds every session, not only those agent view
lists. `claudes s` and `claudes sessions` are short for it. `session ls` takes
`--in PATH` (`-i`), or a path target such as `.`, for sessions run in a
directory and below it, and `--since 7d` (`-l`, for "last") for recent ones.
`--running` keeps only the sessions running now, the rows whose `RUNNING` column
says `yes`, and `--stopped` keeps the rest. They go with every other flag, but
not with each other. `--wide` adds a `BRANCH` column with the git branch each
session ran in. `session where --one` fails unless exactly one session matches,
for scripts. `session resume` refuses a session that is still running, since
resuming it would start a copy; `--bg` (`-b`) resumes in the background. A
session whose directory is gone is refused too: copy it to another one first,
with `claudes session mv NAME DIR`. `session search` finds a session by what was
said in it; see [Searching past sessions](#searching-past-sessions).

`session ls` shows the space each session takes on disk: its transcript, its
subagent transcripts and tool results, older copies `session mv` left, and
Claude Code's backups of the files it edited, under `~/.claude/file-history`.
Sizes count the bytes in each file, never follow a link, and read the same on
every platform. `--sort size` lists the biggest first, and `session show` breaks
one session's size down. `session show` also reads the whole transcript to count
the prompts, slash commands, tool calls, and file edits, and says where the name
came from: `/rename`, agent view, or Claude Code's own title. `session du` (or
`df`) adds it all up by project directory, biggest first, and counts leftovers:
subagent and file-history directories whose transcript is gone. `--top 10`
(`-t 10`) also lists the 10 sessions that take the most space, with the share
their sidecar directory of tool results and subagent transcripts takes.

### Searching past sessions

`session search QUERY...` (or `grep`) finds sessions by what was said in them,
best first. A session must match every word. Each word matches in any case at
the start of a word, so `lock` matches `locks`, `locking`, `fileLock`, and
`/src/lock.go`, but not `block`. A word starts after a character that is not a
letter or a digit, such as a space, a slash, or an underscore, and at an
upper-case letter after a lower-case one. Chinese, Japanese, Korean, Thai, and
the other scripts written without spaces between words start a word at every
character, so `東京` matches in `私は東京に行きました`. A word that starts with
punctuation, such as `.go`, matches anywhere. Quote words to match them as a
phrase. It reads every transcript in full, on your computer and with no model
call, so a search costs no tokens. It looks in four places, which rank in this
order:

1. The session's name.
2. The prompts you typed.
3. Claude's replies.
4. Claude's tool calls: the commands it ran, and the paths and patterns it used,
   but not the text it wrote into files.

It skips slash commands, what the tools returned, which `--tools` adds, and the
text Claude Code adds itself, such as reminders and compaction summaries. That
text repeats across sessions and would match everywhere.

The closer your words are to each other, the higher a session ranks, by its best
single prompt, reply, or tool call. So one prompt about a `lock race` outranks a
session that says `lock` in one place and `race` in another. A match in the name
counts most, then one in your prompts, Claude's replies, and tool calls. More
matches and recent activity rank a session a little higher.
[Decision 32](decisions.md#32-session-search-scans-every-transcript-with-no-index)
has the formula.

Each line shows the best match in context, from the best record, and `-o json`
gives each session's best records. It shows 20 sessions; `--top N` (`-t`)
changes that, and `--top 0` shows them all. Resume one with `session resume ID`.
These flags narrow the search:

1. `--who you` or `--who claude` matches QUERY only in your prompts or only in
   Claude's replies.
2. `--ran TEXT` keeps sessions where Claude's Bash tool ran a command containing
   TEXT. It misses commands Claude ran with its PowerShell tool on Windows;
   QUERY finds those. `--touched PATH` keeps sessions where Claude edited or
   wrote a file whose path contains PATH. Neither needs QUERY.
3. `-e PATTERN` (`--regexp`) matches a regular expression, alone or as well as
   QUERY, in [Go's RE2 syntax](https://pkg.go.dev/regexp/syntax): Perl's,
   without lookaround or backreferences. It matches anywhere, not only at the
   start of a word, and is case-sensitive unless it starts with `(?i)`.
4. `--in PATH` (`-i`) and `--since AGE` (`-l`) narrow the sessions searched, as
   in `session ls`, and `--branch NAME` keeps those that ran on a git branch.

Search masks secrets in what it prints, in text and in `-o json`: the session's
name and every snippet. Each secret prints as `[redacted]`:

1. Provider keys, such as `sk-…`, `sk-ant-…`, `ghp_…`, `gho_…`, `github_pat_…`,
   `xoxb-…`, `AKIA…`, `AIza…`, and `glpat-…`.
2. The credential after `Authorization: Bearer`, `Basic`, or `token`.
3. The value of a name that ends in `KEY`, `TOKEN`, `SECRET`, `PASSWORD`, or
   `PASSWD`, as in `export GITHUB_TOKEN=…`, `--password=…`, or `"api_key": "…"`.
   The name stays, so it prints `GITHUB_TOKEN=[redacted]`. A value shorter than
   six characters stays, and so does one that names a secret, such as
   `$GITHUB_TOKEN` or `<token>`.
4. The user and password in a URL, as in `https://user:pass@host`.
5. The body of a private key block.

Matching still reads the text as written, so a word inside a masked value finds
its session. Masking goes by shape, so a secret of a shape it does not know
still prints. `--no-redact` prints everything as it was written.

### Moving sessions between machines

`session export` writes a past session to a zip archive, and `session import`
unpacks it on another machine, which can run another OS. Nothing in Claude Code
does this: `--teleport` only pulls web sessions down, and `/export` writes text,
not a session you can resume.

```sh
claudes session export api-work --handoff
claudes session import api-work.claudes.zip --resume
```

The archive is a plain zip. It holds the transcript, subagent transcripts, tool
results, and file history, so `/rewind` still works, and a `manifest.json` that
records where the session ran
([Session archives](reference.md#session-archives)). `--output` (`-o`) names it,
and the name must end in `.zip`. It defaults to `NAME.claudes.zip` in the
current directory. An existing file is refused unless you pass `--force`.

It holds everything the session saw, secrets included. Claudes writes the file,
tells you where it is, which session it holds, and that secrets may be in it,
and stops there. How it travels, and whether you encrypt it first, is up to you.

These stay behind:

1. **Uncommitted changes, and commits you haven't pushed.** Code travels with
   git.
2. **The project's memory,** which Claude Code keeps beside the transcripts.
3. **Logins, background jobs, and pins.**

`export` refuses a running session, since what it says after the export would
not travel. The session running Claudes is the exception: the archive holds it
up to the moment of the export.

`--handoff` adds `handoff.md`, a note your own Claude writes under fixed
headings: Goal, Where it stands, Next steps, Open questions, and Files in play.
Claudes runs
`claude -p --resume ID --fork-session --no-session-persistence PROMPT`, so the
session's own transcript stays as it was and no extra session is saved. It costs
one model call, so it is opt-in. A failed call writes no archive, as when the
session's directory is gone. The note reaches the session only through
`import --resume`.

On the other computer, run `import` inside your clone of the repository. It
unpacks the session into the clone of its git remote that Claudes finds in the
current directory, or in a directory a past session ran in. `--to DIR` names the
directory instead. You need `--to` when Claudes finds no clone, or several
outside the current directory, and when the session ran in no git repository or
its directory was gone at export. The session goes into the account Claudes runs
as, or the one `--account` (`-A`) names, through the same staged copy
`session mv` makes, so a failure leaves nothing behind.

Paths in the session's records are mapped to this machine by these rules:

1. The repository's top directory, or the session's directory outside a
   repository, to `DIR`.
2. The old home directory to this one, so a different user name works.
3. Each `--map OLD=NEW`, for a different drive, a WSL path such as
   `--map 'C:\=/mnt/c'`, and the like. `OLD` is written as the old machine wrote
   it.

The rule with the longest matching old path wins, and a tie goes to the rule
listed first. Separators and drive letters are converted, matching ignores case
for a session from Windows or macOS, and macOS's `/private/var` matches `/var`.
Claudes maps each record's `cwd`, the `file_path`, `path`, and `notebook_path`
of each tool call's input, and the files a file-history snapshot tracks. Message
text, tool output, and saved tool results keep the old paths, and a path no rule
matches stays as it was. Each import prints the rules and how many paths each
mapped. `--dry-run` (`-n`) prints the same and writes nothing.

`import` refuses:

1. A session id this machine already has, in any account.
2. An archive of a format this Claudes does not know. A newer format asks you to
   upgrade Claudes.
3. An archive with an entry that is a link, an absolute path, a path that climbs
   out with `..`, or a name `export` never writes.
4. When recent sessions live in project directories Claudes would not name that
   way, as `session mv` does. `--force` goes ahead.

Without `--resume`, `import` prints the resume command and sends nothing.
`--resume` (`-r`) resumes the session in this terminal, in a directory that must
exist, and `--resume --bg` (`-b`) resumes it in the background. The first prompt
it sends holds facts Claudes writes, then `handoff.md` when the archive has one.
The facts are the old and new directories, the OS change, the rules and what
they mapped, the git remote and branch on both machines, and what did not
travel: uncommitted changes when `git status` differs, a background job, and a
pin. When `claude` cannot take that prompt as an argument, as npm's `claude.cmd`
shim on Windows cannot take a line break, Claudes writes it to `arrivals/ID.md`
in its state directory and asks the session to read that file instead.

### Moving a session to another directory

`session mv` (or `move`) copies a session's transcript, with its subagent
transcripts and tool results, into the project directory Claude Code uses for
`DIR`, which must already exist. Use it after cloning a repository mid-session,
or when the work outgrew its directory. It keeps the original and prints the
command that removes it, then the command that resumes the copy.

The project's memory, which Claude Code keeps beside the transcripts, stays with
the old directory.

It refuses:

1. A running session, except the one running Claudes: copy that one, then exit
   it and run the printed command.
2. When it cannot tell which sessions run, unless you pass `--force`.
3. When `DIR` already holds a copy, which may have newer work, or a subagent
   directory of the session.
4. When recent sessions live in project directories Claudes would not name that
   way, so it would copy to the wrong one. `--force` goes ahead.
5. When `claude agents` lists something Claudes does not recognize, before it
   removes a job (see [Compatibility](reference.md#compatibility)). `--force`
   goes ahead, and also lets `session resume --bg` start one.

It copies into a temporary directory first and renames the copy into place, so a
copy that fails partway leaves nothing behind, and running `mv` again starts
over.

`--resume` (`-r`) resumes the copy at once, and `--rm` moves the original to the
system trash once every file of the copy matches it byte for byte.
`--rm --purge` deletes it for good. `--rm` refuses the session running Claudes,
which writes to its transcript until it exits.

For a stopped background session, `mv` also removes its job with `claude rm`, as
`gc` does, and keeps the options Claude Code saved for the job, such as
`--model` and `--permission-mode`. A job wakes in the directory it started in,
wherever `claude --bg --resume` runs from, so the old job would resume the
session in the old directory. The next `session resume --bg` starts a new job in
`DIR` with the saved options. `mv` keeps the job, and says why, when:

1. The job is not stopped, such as one that started again after Claudes listed
   it.
2. The session is paused, since `claudes resume` wakes it where it was paused.
3. Claudes cannot read the job's saved options, such as a `state.json` without
   its `respawnFlags`.

Until such a job is gone, `session resume --bg` refuses the session and prints
the `claudes gc` command that removes the job. When `claude rm` fails or leaves
the job listed, `mv` shows claude's output and the same `claudes gc` command.

A copy's transcript still names the old directory until it is first resumed from
the new one, so Claudes records each move in `moves.json`, with the options of
any job it removed. `session where`, `cd`, and `session resume` then use the new
directory right away.

`mv` copies rather than moves, so a failure cannot lose the original
([decision 20](decisions.md#20-past-sessions-come-from-their-transcripts)).
Claudes also reads the `relocated` entry Claude Code writes in a transcript it
moved itself, so such a session resumes from its new directory.

### Cleaning up past sessions

`session gc` moves past sessions to the system trash: the macOS Trash, the
Windows Recycle Bin, or the freedesktop.org trash on Linux. Each goes with
everything Claude Code keeps for it: transcript, subagent transcripts and tool
results, older copies, file history, session-env directory, and debug log.
[Restoring past sessions](#restoring-past-sessions) says how to put one back.
`--purge` deletes them for good, and so does Windows, without asking, for an
item too big for the Recycle Bin or on a drive without one. `--dry-run` shows
the plan and what it frees, and `--confirm` asks y/N first.

| Kind               | What it takes                                                                                          | Without flags | With `--junk` |
| ------------------ | ------------------------------------------------------------------------------------------------------ | ------------- | ------------- |
| `--empty`          | Sessions that never got a prompt                                                                       | yes           | yes           |
| `--copies`         | Older copies `session mv` left, keeping the newest                                                     | yes           | yes           |
| `--leftovers`      | Subagent and file-history directories whose transcript is gone                                         | yes           | yes           |
| `--trivial`        | Sessions that only ran slash commands, such as `/login`, or got one prompt, and made no tool call      | -             | yes           |
| `--headless`       | One-shots a program ran with `claude -p` or the Agent SDK: one prompt, any tool calls, no file changed | -             | yes           |
| `--gone`           | Sessions whose directory no longer exists                                                              | -             | -             |
| `--older-than 90d` | Sessions last active longer ago than that                                                              | -             | -             |

[`--sidecars`](#trimming-big-sessions) trims sessions instead. A kind flag
replaces the default kinds for one run, and `session.gc.kinds` in
[Configuration](reference.md#configuration) changes them for good. Without
flags, `session gc` ends its plan with what `--junk` would take besides.
`--junk` leaves out `--gone`, which also matches a disk that is only unplugged,
and `--older-than`, since age says nothing about value. Targets remove exactly
the sessions named.

When in doubt, a session stays:

1. `session gc` never removes a running session, one agent view still lists
   (`claudes gc` removes those from the list first), a parked one, or the
   session running Claudes.
2. Without targets, it also leaves alone anything that changed in the last day.
3. Claude Code adds and renames record types. A transcript with a type Claudes
   does not know, or a line that does not parse, is never empty, trivial, or
   headless.
4. A session named with `/rename`, one an agent team's lead started, one with
   file history, and one whose transcript is over 2 MB are never trivial or
   headless.
5. It checks again which sessions run just before removing, and only removes
   paths under `~/.claude` named by the session's id.

#### Trimming big sessions

`--sidecars` keeps every session and trims its sidecar directory instead, which
is often most of a big session (`session du --top 10` shows how much). It takes
the big command outputs Claude Code saved under `tool-results`. The transcript
keeps a preview of each, so the session resumes with everything the model saw,
but cannot read a saved output again. With `--older-than 30d`, it also takes the
subagent transcripts of sessions idle that long. Such a session still resumes,
but cannot continue a subagent it ran, and `claudes logs X/TEAMMATE` has nothing
to show. With `--sidecars`, `--older-than` removes no whole session.

#### What Claude Code offers

Claude Code has two related tools. `claude purge [path]` deletes a whole
project's data for good: its transcripts, tasks, file history, and its entry in
`~/.claude.json`. And a program that runs `claude -p` can leave no session
behind at all by passing `--no-session-persistence`.

### Sorting past sessions

`session triage` sorts past sessions into three groups and changes nothing:

1. **Remove:** what `session gc --junk` takes: the default kinds, and trivial
   and headless sessions. It prints the `session gc` command that removes them,
   which names each session when `-i` or `-l` narrows the sort.
2. **Review:** sessions with one prompt, or only slash commands, that changed no
   file and made at most 20 tool calls, and that were neither named with
   `/rename` nor started by an agent team. Whether to keep one takes reading its
   prompt: a commit message or a quick lookup can go, while findings or a
   decision should stay. `-o json` gives each one's first and last prompt, and
   the [agent skill](install.md#agent-skill) tells an agent how to judge them.
   Remove the ones you pick with `session gc ID...`.
3. **Keep:** everything else, counted by reason, such as more than one prompt,
   changed files, or running.

`-i DIR` and `-l 7d` sort only the sessions run in `DIR` or below it, or active
in the last 7 days, and leave out leftover directories, as `session du` does.

### Restoring past sessions

On macOS and Linux, `session restore` puts back what Claudes moved to the trash:
the sessions `session gc` removed, the originals `session mv --rm` removed, and
the team directories and task lists `gc --teams` removed. Without targets, it
lists what it can put back: each session's id, when it went to the trash, its
size, its directory, and its name. `-o json` adds each file, where it went in
the trash, and the command that moved it. `session restore ID` puts every file
of that session back where it came from, so the session resumes as before.
`--dry-run` lists the files it would put back, and `--confirm` asks first.

One session's files come from four places, `projects`, `file-history`,
`session-env`, and `debug`, and the macOS Trash keeps no record of where a file
came from. So Claudes records each file it moves to the trash, and where it
went, in `trashed.json`. `--purge` records nothing, since nothing is left to put
back.

It refuses, and puts nothing back, when:

1. Something is at a file's original path, such as a transcript Claude Code
   wrote again. Claudes never replaces a file.
2. A file is no longer in the trash, such as after you emptied it. It names the
   file. Once every file of a session has left the trash, Claudes forgets the
   session.
3. One path went to the trash twice, as after two `session gc --sidecars` runs
   on one session, since Claudes cannot tell which to put back. It names both,
   so you can move the one you want by hand.

A file it cannot move back, such as one whose directory is now a file, stays in
the trash and in `trashed.json`. Claudes reports what came back and what did
not, and running `session restore ID` again tries the rest. A moved session
comes back with its entry in `moves.json`, so it still resumes from the
directory it moved to.

On Linux, Claudes also removes the `.trashinfo` file of each file it puts back,
so the file manager stops listing it.

Windows does not say where in the Recycle Bin a file went, so Claudes records
nothing there, and `session restore` has nothing to list. Open the Recycle Bin,
select the files, and choose Restore, which puts each back where it came from.

## Agent teams

With Claude Code's agent teams on, a session can lead teammates that work in the
same process. `claude agents` lists only the lead; Claudes shows the rest.
`claudes t` and `claudes teams` are short for `claudes team`.

```console
$ claudes team ls
ID        TEAMMATES       TASKS                      DIR       LEAD
62d022d3  writer, tester  1/2 done, working: tester  ~/src/rev  teams-lead
```

- `ls` marks a lead with its teammate count in the `AGENTS` column, such as
  `lead+2`, and `-o json` lists them under `teammates`.
- `claudes team ls` lists the teams with teammates at work, their task progress,
  and who works on the open tasks. `-a` adds every team Claude Code keeps,
  including those whose lead no longer runs.
- `claudes logs LEAD/NAME` prints a teammate's last events from its own
  transcript, and `-f` follows it. In a lead's log, a message from a teammate
  prints as one line, such as `team  tester: idle: Task #2 is complete`.
- Bulk `restart` and `pause` leave a lead with teammates at work alone, since
  its teammates would stop with it and cannot be resumed (see Safety).
- `claudes gc --teams` removes the team directories and task lists Claude Code
  leaves behind: those of sessions that no longer run, are not parked or pinned
  (unless `--pinned`), and have not changed for longer than `--older-than`, 7
  days by default. They go to the system trash, and `--purge` deletes them for
  good. `--dry-run` shows them first.

## MCP servers

`claudes mcp ls` lists the MCP servers Claude Code gives a session, and whether
each one is on. Name a session, past or running, to list the servers of its
directory, or pass `--in DIR` (`-i`). With neither, it lists the current
directory's.

```console
$ claudes mcp ls api
MCP servers in ~/src/api:
NAME                SCOPE    STATE    KIND   PROFILES
browser             user     on       stdio  safe, web
plugin:docs:search  plugin   on       http   safe
repo-tool           project  pending  stdio  -
issue-tracker       user     off      http   web
```

1. `SCOPE` says where the server comes from: `user` is `mcpServers` in
   `~/.claude.json`, `local` is that directory's entry there, `project` is a
   `.mcp.json` in the directory or one above it, `plugin` is an enabled plugin,
   and `managed` is an administrator's `managed-mcp.json`. When two scopes
   define one name, Claudes lists the one Claude Code uses: local, then project,
   then user, then plugin. A `managed-mcp.json` replaces all the others.
2. `STATE` is `on`, `off` when `/mcp` turned the server off in that directory,
   or `pending` for a project server nobody has approved or rejected yet. Claude
   Code saves that answer in `~/.claude.json` or a settings file, as
   `enableAllProjectMcpServers`, `enabledMcpjsonServers`, or
   `disabledMcpjsonServers`. A rejected server is off.
3. `KIND` is the transport, such as `stdio`, `http`, or `sse`.
4. Servers that are on come first, then pending ones, then those that are off,
   each by name, so what a session loads reads first.

Claudes never prints a server's command, arguments, environment, headers, or
URL, because they can carry tokens.

The files Claudes reads are not a stable Claude Code interface. A field it
cannot read shows `-`, and a file it cannot read gets a warning while the rest
of the list still prints. Claudes does not show claude.ai connectors or servers
passed with `--mcp-config`, and does not apply the `allowedMcpServers` and
`deniedMcpServers` settings.

### MCP profiles

A profile names the servers that stay on for one kind of work. Profiles live
under `mcp.profiles` in [config.yaml](reference.md#configuration), and
`claudes config edit` changes them.

```yaml
mcp:
  profiles:
    safe: [browser, "plugin:docs:search"]
    web: [browser, issue-tracker]
```

`claudes mcp profiles` lists them, and warns about a name that matches no server
Claudes can find: one of the current directory's, any directory's in
`~/.claude.json`, or an installed plugin's. `claudes mcp ls --profile safe` adds
a `PROFILE` column with each server's state under that profile, next to the
current one. The `PROFILES` column of `mcp ls` names the profiles that keep each
server on.

`mcp ls` and `mcp profiles` only read.

## Following a session

`claudes logs NAME` prints a background session's recent screen, as
`claude logs` does. `-f` follows the session's transcript instead: each prompt,
reply, tool call, and turn's end prints as one line as it happens, until Ctrl-C,
and the session keeps running. `--tail N` (`-t N`) starts with the last N
events, 10 by default with `-f`, or prints them and exits without `-f`. Both
work for interactive and finished sessions too.

`claudes attach NAME` opens a running background session in this terminal. For a
stopped one, run `claudes resume NAME` first.

```console
$ claudes logs -f api --tail 2
20:41:45 you    Run the tests.
20:41:47 tool   Bash: go test ./...
20:41:58 claude All 214 tests pass.
20:41:59 turn   done in 14s
```

## Accounts

Claudes treats each Claude Code directory as an account. `~/.claude`, or
`$CLAUDE_CONFIG_DIR` when it is set, is always one. People who run several
Claude accounts side by side have more, and Claudes finds them in two places:

1. **cswap.** When [claude-swap](https://github.com/realiti4/claude-swap)
   (`cswap`) is on `PATH`, `~/.claude` is an account, and so is each profile
   `cswap run` starts sessions in, under `sessions` in cswap's backup directory.
   A profile counts when its leading number names an account in cswap's
   `sequence.json`, the rest of its name matches that account's email, and it
   holds `.claude.json` or `jobs`. A profile of a removed account, or of a slot
   cswap gave another email, is skipped. Without `cswap` on `PATH`, Claudes
   reads none of its profiles.
2. **config.yaml.** `accounts.dirs` names directories by account. A directory
   that is already an account takes the name, and any other becomes an account,
   such as one another tool runs `claude` in. `accounts.cswap: false` leaves
   cswap out. See [Configuration](reference.md#configuration).

An account's name is its `config.yaml` name, else its cswap alias, else its
cswap email. `~/.claude` takes the name of the cswap account it is logged in as,
so it can share a name with that account's profile. An account with no such name
goes by its directory, such as `~/.claude`.

Every command that lists or acts on sessions covers every account, and
`--account ACCOUNT` narrows it to one. `session restore` is the exception: it
lists what went to the trash from every account, whatever you pass. Bulk
commands take every account's sessions by default. ACCOUNT is a `config.yaml`
name or, as cswap takes them, an account number, an alias in any case, or an
email, tried in that order. An email two cswap accounts share is an error that
asks for the number. An account that `~/.claude` and a profile both hold selects
both directories. An account with no name of its own goes by its directory, as
`ls` shows it or as an absolute path. `config`, `upgrade`, and `doctor` take no
`--account`.

With more than one account, `ls` adds an `ACCOUNT` column, `team ls` does too,
plans name each session's account, and `-o json` adds an `account` key. With one
account, the output is the same as without accounts.

Each account keeps its own background sessions, daemon, pins, agent teams, and
MCP settings in its `.claude.json`, so:

1. Every `claude` call for a session runs with that session's account in
   `CLAUDE_CONFIG_DIR`, so a restart, ping, or resume stays on the session's own
   login and daemon. `~/.claude` runs with the variable unset: Claude Code names
   its keychain entry after the variable's exact value, so spelling out
   `~/.claude` would read as another login.
2. A command printed to resume a session of another account sets
   `CLAUDE_CONFIG_DIR` first. In PowerShell it stays set in that terminal.
3. Pins protect a session in its own account, and `pin` writes that account's
   `pins.json`.
4. The park file records each session's account, so `resume` brings it back
   under the same one.
5. `mcp ls` lists the servers of each account the command covers, one table
   each.

Past sessions belong to no single account: cswap links each profile's `projects`
to `~/.claude/projects`, so a conversation resumes under any of them. The
`session` commands read each distinct projects directory once, and list a
session once. `session resume` resumes under the account Claudes runs as, or the
one `--account` names. `session gc` and `session restore` handle a session's
`file-history` and `session-env` in every account, since each profile keeps its
own.

`claudes doctor` lists each account and where Claudes found it, and checks each
one's sessions, pins, and teams. With cswap on `PATH`, it runs
`cswap list --json` and warns when cswap's accounts differ from what Claudes
read in `sequence.json`. It also warns when a profile Claudes skips still runs
background sessions, and says how to add it under `accounts.dirs`. Everyday
commands read cswap's files and never run `cswap`, which starts Python and asks
for each account's usage.

### Moving sessions

`claudes hop TARGET... ACCOUNT` moves running sessions to another account, as
`claudes restart TARGET... --to ACCOUNT` does. Each session is parked and
stopped under its own account, then resumed under ACCOUNT, as a background job
when it was one. The new job gets the old job's name and options, such as
`--model`, and its pin. Once the session runs under ACCOUNT, `claude rm` removes
the old job, so `claude --bg --resume` in the old account cannot wake a second
copy.

A background session moved away from the account that started it would stop at
its next prompt to ask whether it may run there, with no one to answer. So the
new job also gets a `--settings` that turns that question off, merged into the
session's own `--settings` when it has one. Moved back to the account that
started it, the session loses that setting again. When its `--settings` names a
file, or a job under ACCOUNT wakes with options of its own, the plan notes that
the session may ask. Answer it in `claudes attach`.

hop's last argument must name an account, or hop changes nothing, so a forgotten
account never reads as a session. `--to` moves only named sessions. A session
already in ACCOUNT is left as it is. `--ping`, `--interactive`,
`--interactive-bg`, `--parallel`, and `--dry-run` work as in `restart`. The
session running Claudes goes last and stays parked, since it cannot resume
itself once stopped: `claudes resume` brings it back under ACCOUNT. When ACCOUNT
names both `~/.claude` and a cswap profile, sessions go to `~/.claude`.

Claudes refuses before it stops anything when `claude` under ACCOUNT could not
resume a session the way it ran: its transcript is missing from ACCOUNT's
`projects`, as in an account `accounts.dirs` adds that does not share them, or
ACCOUNT already has a job for it in another directory. It also refuses a job
whose saved options it cannot read, unless `--force`.

A move cut short leaves the session parked under ACCOUNT, with its old job in
place. `claudes resume` finishes it. A stopped session moves with
`claudes session resume NAME --account ACCOUNT`.
