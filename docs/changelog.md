# Changelog

## [0.13.0](https://github.com/uvw/claudes/compare/v0.12.0...v0.13.0) (2026-12-21)

### Features

- **upgrade:** install and upgrade claudes with scoop
  ([#65](https://github.com/uvw/claudes/issues/65))
  ([9894596](https://github.com/uvw/claudes/commit/989459693b9480c8902d95a239a5807426b90b36))

### Bug fixes

- **deps:** update the indirect modules claudes ships
  ([#62](https://github.com/uvw/claudes/issues/62))
  ([e037f13](https://github.com/uvw/claudes/commit/e037f13fcd21631d0df58d329c966c087fe13478))
- **procs:** let a session save after ctrl-break
  ([#66](https://github.com/uvw/claudes/issues/66))
  ([761b09e](https://github.com/uvw/claudes/commit/761b09ed496891c4c23c7a5d77c4c74419084546))

## [0.12.0](https://github.com/uvw/claudes/compare/v0.11.1...v0.12.0) (2026-12-20)

### Features

- **cli:** add a global --color flag
  ([#56](https://github.com/uvw/claudes/issues/56))
  ([1dfbab5](https://github.com/uvw/claudes/commit/1dfbab56171312bae39588b849eff53c8a30728e))

## [0.11.1](https://github.com/uvw/claudes/compare/v0.11.0...v0.11.1) (2026-12-18)

### Bug fixes

- **cli:** keep a moved session from stopping to ask about its new account
  ([#55](https://github.com/uvw/claudes/issues/55))
  ([40230e5](https://github.com/uvw/claudes/commit/40230e56c473088e72f1e2be1c7a9343724cbf6c))
- **transcripts:** know the data-flow and derived-from records Claude Code now
  writes ([#51](https://github.com/uvw/claudes/issues/51))
  ([115b22b](https://github.com/uvw/claudes/commit/115b22bbb0b5f212e6dd72ceaae5ec7b936a851a))

## [0.11.0](https://github.com/uvw/claudes/compare/v0.10.1...v0.11.0) (2026-12-18)

### Features

- **cli:** export and import past sessions across machines
  ([#49](https://github.com/uvw/claudes/issues/49))
  ([a704261](https://github.com/uvw/claudes/commit/a704261d671d5cc0e683a5ec87feb49b135c097b))
- **cli:** list sessions by directory with path targets and --in
  ([#48](https://github.com/uvw/claudes/issues/48))
  ([fcdf198](https://github.com/uvw/claudes/commit/fcdf198b0c641b816e12fedbc9af377597e672d6))
- **cli:** move sessions between accounts, and add short flags, aliases, and
  config defaults ([#45](https://github.com/uvw/claudes/issues/45))
  ([523b05e](https://github.com/uvw/claudes/commit/523b05e1294b1d42478e609b169d889524ccfae5))

### Bug fixes

- **cli:** report a job claude rm left listed, and test against claude code
  2.1.353 ([#43](https://github.com/uvw/claudes/issues/43))
  ([2ff6d1d](https://github.com/uvw/claudes/commit/2ff6d1dad90ea4c3792f651ac8c514e407911349))
- **jobs:** count running monitors under SHELLS
  ([#47](https://github.com/uvw/claudes/issues/47))
  ([0af9ea9](https://github.com/uvw/claudes/commit/0af9ea9bb334c119f6d0c213dee20067c3722d0b))

## [0.10.1](https://github.com/uvw/claudes/compare/v0.10.0...v0.10.1) (2026-12-18)

### Bug fixes

- **transcripts:** know the api-request-route record Claude Code now writes
  ([#39](https://github.com/uvw/claudes/issues/39))
  ([6a943a8](https://github.com/uvw/claudes/commit/6a943a8247d31c4d74c0555b96918e04b314c96c))

## [0.10.0](https://github.com/uvw/claudes/compare/v0.9.1...v0.10.0) (2026-12-16)

### Features

- **cli:** restart, pause, resume, and ping a few sessions at a time
  ([#37](https://github.com/uvw/claudes/issues/37))
  ([ea771dc](https://github.com/uvw/claudes/commit/ea771dc0d34b24918537db2daefc89da635f9b4a))

### Bug fixes

- **cli:** check only the session in hand when a command lists again
  ([#36](https://github.com/uvw/claudes/issues/36))
  ([9812ad3](https://github.com/uvw/claudes/commit/9812ad3b4c7981731539304c142e93b43c71f39d))
- **deps:** build with go 1.27.5 for four standard library vulnerabilities
  ([#33](https://github.com/uvw/claudes/issues/33))
  ([1be529f](https://github.com/uvw/claudes/commit/1be529fb505146e8ab054fe0455f6b580feff3ad))
- **deps:** Bump golang.org/x/sys from 0.50.0 to 0.51.0 in the golang-x group
  ([#29](https://github.com/uvw/claudes/issues/29))
  ([81f92d1](https://github.com/uvw/claudes/commit/81f92d1789ca0778a65c1c37d9b6f8b322e10ce3))

## [0.9.1](https://github.com/uvw/claudes/compare/v0.9.0...v0.9.1) (2026-11-26)

### Performance

- **cli:** list every account at once
  ([#20](https://github.com/uvw/claudes/issues/20))
  ([0a52ae2](https://github.com/uvw/claudes/commit/0a52ae25d542185d4486bae899912e9cc81f663e))

## [0.9.0](https://github.com/uvw/claudes/compare/v0.8.1...v0.9.0) (2026-11-26)

### Features

- manage sessions across several claude accounts, including cswap profiles
  ([#17](https://github.com/uvw/claudes/issues/17))
  ([9dd3dfa](https://github.com/uvw/claudes/commit/9dd3dfa998624c4a954fe24d0b170c8e6ef4a612))

## [0.8.1](https://github.com/uvw/claudes/compare/v0.8.0...v0.8.1) (2026-11-23)

### Bug fixes

- **claude:** end claude agents with claudes on Windows, as exec does on Unix
  ([#13](https://github.com/uvw/claudes/issues/13))
  ([9b2a87d](https://github.com/uvw/claudes/commit/9b2a87d21d60a486db953370a7da0851e639bc53))
- **procs:** send Ctrl-Break before killing an interactive session on Windows
  ([#15](https://github.com/uvw/claudes/issues/15))
  ([1e05ce4](https://github.com/uvw/claudes/commit/1e05ce46a26e5152e2abb2878f32dfd56904c210))

## 0.8.0 (2026-11-22)

### ⚠ BREAKING CHANGES

- **cli:** `claudes ping TARGET MESSAGE` no longer sends MESSAGE. Use
  `claudes ping TARGET -m MESSAGE`.

### Features

- **cli:** add session gc --headless and --junk, and say what --junk would add
  ([#9](https://github.com/uvw/claudes/issues/9))
  ([e5c3ca2](https://github.com/uvw/claudes/commit/e5c3ca27e32d54c251ea3e55e7b87bc169488d48))
- **cli:** ping several sessions, with the message in -m
  ([a1a150a](https://github.com/uvw/claudes/commit/a1a150a9f4c30eb8ca7efa13ed9f6bd4cbac13c0))

### Bug fixes

- **deps:** Bump charm.land/lipgloss/v2 from 2.1.0 to 2.1.1 in the gomod group
  ([5fbc13e](https://github.com/uvw/claudes/commit/5fbc13eb0761981eb0a4b5fa9f27fb39d9da5e67))
- **hack:** open the token pages on Windows from Git Bash and WSL
  ([#11](https://github.com/uvw/claudes/issues/11))
  ([03a1f42](https://github.com/uvw/claudes/commit/03a1f42db28d6e96b71e31db14e1a985f3d31ee5))

## 0.7.0 (2026-11-20)

### Features

- **cli:** restore what session gc moved to the trash

### Bug fixes

- **cli:** forget a moved session's records when session gc removes it
- four bugs fuzzing found in search and printed commands, and weekly fuzz tests

## 0.6.0 (2026-11-18)

### Features

- **cli:** filter session ls by running state, and take today, yesterday, week,
  and month for durations

### Bug fixes

- **cli:** cut long branches and fit names to the terminal in every table
- **cli:** show session ls's branch column only with --wide

## 0.5.0 (2026-11-18)

### Features

- **cli:** add short forms for the flags typed most often
- **cli:** carry a stopped background job over in session mv
- **cli:** list the MCP servers a session or directory has with claudes mcp ls
- **cli:** mask secrets in session search and rename --limit to --top
- **cli:** search past sessions by what was said in them
- **cli:** shorten long directories to fit every text table
- **cli:** show running subagents in ls, and more with --wide
- **cli:** warn in doctor when Claude Code may write pins without the lock
- **procs:** read process start times from /proc on linux
- **safefile:** replace open files with posix rename semantics on windows

### Bug fixes

- **claude:** drop the child-notes and effort variables when starting claude
- **cli:** add --confirm to gc and session gc, and lay out cli by command
- **cli:** close safety gaps in gc, session mv, pause, and their hints
- **cli:** trash what gc --teams and session mv --rm remove, and survive SIGTERM
  and a suspend
- **deps:** Bump charm.land/lipgloss/v2 from 2.0.6 to 2.1.0 in the gomod group
  across 1 directory
- **hack:** date the names of the release tokens so a renewal can be made
- judge sessions only on records claudes knows, and harden moves and renames
- **procs:** bound the start time read from /proc
- **procs:** refuse a process that started after its session
- **procs:** stop an npm-installed claude code on windows
- **style:** follow the clicolors convention, and check Claude Code's formats
  weekly

## 0.4.0 (2026-11-17)

### Features

- **cli:** give every table the same column order and cut long names
- **cli:** list the biggest sessions with session du --top
- **cli:** remove sessions that did nothing with session gc --trivial
- **cli:** sort past sessions into remove, review, and keep with session triage
- **cli:** trim saved outputs and old subagents with session gc --sidecars
- say directory instead of folder everywhere

## 0.3.0 (2026-11-16)

### Features

- **cli:** take pinned sessions in bulk with --pinned

### Bug fixes

- **cli:** read a running session's version from the binary it runs

## 0.2.1 (2026-11-16)

### Features

- **cli:** answer to t and teams for claudes team

### Bug fixes

- **safefile:** wait for a lock that another process is removing on windows

## 0.2.0 (2026-11-16)

### Features

- **cli:** add claudes init fish, so claudes cd works in fish
- **cli:** answer to s and sessions for claudes session
- **cli:** remove empty, copied, and leftover sessions with session gc
- **cli:** show how much disk space sessions take
- **cli:** upgrade claudes in place with claudes upgrade
- **release:** install claudes with one command on macos, linux, and windows
- **release:** publish each release to homebrew and winget

### Bug fixes

- **e2e:** report a failed close of the fake's call log
- **release:** find the release pull request when formatting its changelog

## 0.1.0 (2026-11-15)

### Features

- add paths, atomic files, quoting, process control, and matching
- check Claude Code compatibility, and read transcripts and agent teams
- **claude:** reach the claude command line through one client
- **cli:** add the claudes commands and the agent skill
- read and write agent view's jobs and pins, the park file, and config.yaml

### Bug fixes

- **cli:** keep --verbose from passing through, and report refusals and failures
  in full
- **cli:** match sessions whose folder was recorded through a link
