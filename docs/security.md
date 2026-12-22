# Security

## Supported versions

Only the latest release gets fixes.

## Reporting a problem

Report it privately through GitHub's [private vulnerability reporting][report].
Please don't open a public issue for it.

[report]: https://github.com/uvw/claudes/security/advisories/new

Include:

1. The Claudes version (`claudes --version`) and the Claude Code version
   (`claude --version`).
2. Your operating system and shell.
3. What an attacker could do, and the steps to show it.

These are in scope, and so is anything else that crosses the line
[below](#what-claudes-reads-writes-and-sends):

1. An archive that makes `session import` write outside the session's
   directories, or run something.
2. Claudes acting on the wrong session, process, or file.
3. Injection through the commands and names Claudes prints.
4. Session content or a secret going anywhere you didn't send it, or a file
   others can read that they shouldn't.
5. `claudes upgrade` or an install script accepting a download it should refuse.

A secret that `session search` prints unmasked is worth an issue, not a private
report, unless masking can be tricked on purpose.
[Masking goes by shape](guide.md#searching-past-sessions) and misses what it
doesn't know.

## What Claudes reads, writes, and sends

Your sessions stay inside your trust boundary. Claudes never carries them across
it:

1. **Online:** Claudes itself goes online only for `claudes upgrade`, to fetch a
   release from GitHub.
2. **To Claude:** what a session holds goes only to your own Claude, and only
   when you ask: a ping, a resume, a move to another account of yours, or the
   note `session export --handoff` has the session write.
3. **To a file:** `session export` writes an archive with mode 0600, says where
   it is and that it holds everything the session saw, secrets included, and
   stops there. The archive is a plain zip. Whether to encrypt it, and how it
   travels, is your call.

It reads Claude Code's own files: transcripts, jobs, pins, teams, task lists,
settings, and MCP configuration. It also reads cswap's list of accounts, when
cswap is installed. Two things it reads can come from someone else: an archive
you give `session import`, and a repository's own settings and `.mcp.json`.

It writes:

1. Its own files: `config.yaml`, and `parked.json`, `moves.json`,
   `trashed.json`, `run.lock`, and a cached Claude Code version. `arrivals/`
   holds the first prompt of an imported session, handoff note included, when
   `claude` could not take it as an argument.
2. In Claude Code's directory: `pins.json`, the copies `session mv` makes, the
   sessions `session import` unpacks, and the agent skill.
3. Archives, where you run `session export` or where `--output` says.

[Files](reference.md#files) says where each one is.

It removes past sessions (`session gc`), the original after `session mv --rm`,
and leftover team directories and task lists (`gc --teams`). All of them go to
the system trash, unless you pass `--purge` or Windows can't fit one in the
Recycle Bin. `claudes gc` removes finished background jobs through `claude rm`,
which keeps each conversation.

## Checking a download

Every archive and SBOM in a release has a build provenance attestation:

```bash
gh attestation verify claudes_0.1.0_linux_amd64.tar.gz --repo uvw/claudes
```

`checksums.txt` in each release lists the SHA-256 of every archive and SBOM. It
is not attested itself, so check an archive's attestation rather than only its
checksum.
