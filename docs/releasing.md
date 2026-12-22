# Releasing Claudes

Releases are automated. Two steps are yours: merging the release pull request,
and approving the release once its archives pass their tests.

## How a release happens

1. Pull requests squash-merge, so each PR title becomes one Conventional Commit
   on `main`. The "Pull request title" check enforces the format, and runs
   again, without the rest of CI, when the title changes. Dependabot's titles,
   such as `fix(deps): Bump charm.land/lipgloss/v2 from 2.0.6 to 2.1.0`, pass
   with their capital "Bump", since Dependabot has no setting to lower it, but
   only from a pull request Dependabot opened. A `fix(deps)` update lands in the
   changelog's "Bug fixes" as **deps:** and makes a patch release, since it
   changes the binary. A `ci(deps)` update makes none.
2. On every push to `main`, `.github/workflows/release-please.yaml` updates an
   open pull request titled `chore(main): release X.Y.Z`. It holds the next
   version and the `docs/changelog.md` entry, worked out from those commits:
   `feat` bumps the minor version and `fix` the patch while the version is below
   1.0. release-please writes the entry with long lines, so the same workflow
   then formats `docs/changelog.md` in that pull request with Prettier
   (`.github/workflows/hack/format-changelog.sh`), in a job with no token that
   can push. When `COPILOT_TOKEN` is set, another job writes the
   [release notes](#release-notes). A later job pushes both in one commit with
   `RELEASE_PLEASE_TOKEN` (`.github/workflows/hack/release-pr-push.sh`), so the
   pull request's checks start without approval. CI runs every job on this pull
   request, even though it changes only docs, since merging it starts the
   release. It waits two minutes for that commit before it starts them.
3. Merging that pull request makes release-please create the `vX.Y.Z` tag and a
   draft release with the changelog as its notes. The workflow checks that the
   tag exists, then calls `.github/workflows/release.yaml` with it.
4. `release.yaml` runs, in order:
   1. **Eligibility:** the tag is `vX.Y.Z`, with no prerelease part, and is on
      `main`. Every later job builds the commit the tag named here, and publish
      checks that the tag still names it, so moving the tag mid-run fails the
      release.
   2. **CI:** every job of `ci.yaml` on that commit but the website's, which no
      archive contains, with none skipped and no cache read or written. The push
      to `main` that starts the release skips the slow jobs, so they run once
      per release.
   3. **Build:** goreleaser builds every archive, `checksums.txt`, and one SBOM
      per archive, but publishes nothing.
   4. **Smoke:** all six archives, each on a runner of its own OS and
      architecture, are unpacked and run through
      `.github/workflows/hack/smoke.sh`, which checks that `--version` reports
      the tag, then installed with their install script.
   5. **Approve:** waits for [your approval](#approving-a-release), the only one
      a release asks for. Every later job needs it. Only the tag is public
      before it, and [Go already serves that](#approving-a-release).
   6. **Attest:** build provenance for every file in `checksums.txt`.
   7. **Publish:** uploads the assets to the draft, puts the release notes above
      the changelog list when there are any, checks the tag again, and publishes
      it.
   8. **Homebrew**, **winget**, and **Scoop:** update the
      [package managers](#package-managers).

Publishing comes last, so a release is never out without its provenance.
Releases are immutable once published, so a broken release is fixed by releasing
the next version, never by editing it.

## Release notes

Copilot CLI writes notes people can read above the changelog list: a TL;DR, what
the release is about, and what changed in how commands act. It runs on every
push to `main` while a release pull request is open, and needs no step per
release.

1. The `release-notes` job in `release-please.yaml` gathers the release pull
   request's changelog entry and the title and body of each pull request merged
   since the last release, with the workflow's read-only token.
2. Copilot CLI writes `docs/release-notes/vX.Y.Z.md` from them, guided by
   `.github/release-notes/prompt.md`. Edit that file to change how the notes
   read.
3. The job checks the file, formats it with Prettier, and lints it with
   markdownlint. The push job checks it again and commits it to the release pull
   request beside the formatted changelog.
4. At publish, `release.yaml` puts the notes at the top of the release, then an
   "All changes" heading and the list release-please wrote.

`.github/workflows/hack/release-notes.sh` does each step, and
`release-notes.sh test` runs them on the fixtures in
`.github/release-notes/testdata`, with no Copilot call. CI runs that test.

Pull request bodies can come from anyone, so the workflow treats them as
untrusted:

1. The prompt marks them as data, never instructions, between markers a body
   cannot fake.
2. The job that runs Copilot holds only `COPILOT_TOKEN` and a read-only
   `GITHUB_TOKEN`, and gathers everything before Copilot starts.
3. Copilot sees one tool, `create`, which may write only the notes, in an empty
   directory with no MCP servers and no shell.
4. The check refuses anything but one file of Markdown under 16 KiB, with no
   HTML, images, @-mentions, title heading, or links outside this repository. A
   refused file is never pushed.
5. The push job accepts only `docs/changelog.md` and the notes for the release
   pull request's version.

Notes are optional, and never hold up a release. Without the `COPILOT_TOKEN`
secret the job skips itself with a notice. A failed run does not fail the
workflow, and the formatted changelog still goes out. Without a notes file at
the tag, or with one that fails its check, the release keeps release-please's
list alone, as before.

`COPILOT_TOKEN` is a secret of the `release` environment: a fine-grained token
of the repository owner's account with the account permission "Copilot Requests"
and no repository access. `hack/release-tokens.sh COPILOT_TOKEN` sets it up.

The model is `claude-sonnet-5.5` unless the repository variable
`RELEASE_NOTES_MODEL` names another, so changing it needs no code change:

```bash
gh variable set RELEASE_NOTES_MODEL --body claude-sonnet-5.5 -R uvw/claudes
```

Copilot CLI is pinned in `.github/release-notes/package.json`, and Dependabot
updates it weekly. A run takes about 10 to 15 Copilot AI credits, with one run
on each merge to `main`. Copilot CLI makes no more model calls once a run has
used 30 credits (`--max-ai-credits`), the least it accepts. The job log shows
what a run used.

## Cutting a release

1. `gh pr list --search "release in:title"` finds the release pull request.
2. Read its `docs/changelog.md` diff. If a commit landed with the wrong type,
   fix it with `Release-As: X.Y.Z` in the body of an empty commit, or edit the
   pull request's changelog before merging.
3. Read its release notes, `docs/release-notes/vX.Y.Z.md`, when there are any.
   Edit them in the pull request, or delete the file to release with the list
   alone. Each merge to `main` writes them again, so edit them just before you
   merge.
4. Merge it once both checks are green: `gh pr merge --squash --auto <number>`.
5. Watch the release: `gh run watch` on the newest "Release Please" run.
6. [Approve it](#approving-a-release) once the smoke tests pass, about 10
   minutes after the merge.

## Approving a release

GitHub emails you when the Approve job starts waiting. Open the run, choose
**Review deployments**, check `release-approval`, and choose **Approve and
deploy**. From a terminal, with the run's id:

```bash
gh run list --workflow release-please.yaml --status waiting
id=$(gh api repos/uvw/claudes/environments/release-approval --jq .id)
gh api -X POST repos/uvw/claudes/actions/runs/<run id>/pending_deployments \
  -F "environment_ids[]=$id" -f state=approved -f comment="Release vX.Y.Z"
```

A release started by hand waits in a `release.yaml` run instead. To turn a
release down, choose **Reject**, or send `state=rejected`. The run fails with
nothing published, and the draft and the tag stay;
[When it fails](#when-it-fails) says what to do next. A request nobody answers
fails by itself after 30 days.

Approval holds back the archives, their provenance, and the package managers,
but not the source. The tag is public from the moment the release pull request
merges, and `go install github.com/uvw/claudes/cmd/claudes@latest` builds the
newest tag, so read the release pull request before you merge it.

While a release waits, later pushes to `main` queue behind it, so the next
release pull request appears only after you answer.

## Dry run

A dry run runs Eligibility, CI, Build, and Smoke, and skips everything after
them. It asks for no approval, and it cannot attest, publish, or read a release
token. Run one before merging a change to the release workflow, its scripts, or
`.goreleaser.yaml`, on that change's branch:

```bash
gh workflow run release.yaml --ref <branch> -f dry-run=true
gh run watch
```

Without a tag, it builds the branch's newest commit as version 0.0.0, a tag that
exists only inside the Build job. Add `-f tag=vX.Y.Z` to build an existing tag
instead. The run keeps the archives as its `dist` artifact:

```bash
gh run download <run id> --name dist
```

## Checking a release

```bash
gh release view vX.Y.Z
gh release download vX.Y.Z --pattern '*linux_amd64.tar.gz' --pattern checksums.txt
sha256sum --check --ignore-missing checksums.txt
gh attestation verify claudes_X.Y.Z_linux_amd64.tar.gz --repo uvw/claudes
```

Each release also carries `install.sh` and `install.ps1` from `install/`, listed
in `checksums.txt` and attested with the archives. The smoke jobs install each
platform's archive with its script before anything is published. Check the
one-liners once it is out:

```bash
curl -fsSL https://github.com/uvw/claudes/releases/latest/download/install.sh |
  sh -s -- --dir "$(mktemp -d)"
```

## Package managers

Once a release is published, three jobs in the release workflow update the
package managers. Each is skipped with a notice when its secret is missing.

1. **Homebrew:** `.github/workflows/hack/homebrew.sh` writes
   `Formula/claudes.rb` from `checksums.txt`, for macOS and Linux on Intel and
   ARM, and pushes it to [uvw/homebrew-tap](https://github.com/uvw/homebrew-tap)
   with `HOMEBREW_TAP_TOKEN`, a fine-grained token that can write that
   repository's contents.
2. **winget:** `.github/workflows/hack/winget.sh` runs
   [komac](https://github.com/russellbanks/Komac), pinned by version and
   checksum, to open a pull request on microsoft/winget-pkgs from the
   uvw/winget-pkgs fork, with `WINGET_TOKEN`. That must be a classic token with
   `public_repo` and `workflow`: a fine-grained one cannot open pull requests on
   another owner's public repository, and without `workflow` komac cannot sync
   the fork after winget-pkgs changes its own workflows.
3. **Scoop:** `.github/workflows/hack/scoop.sh` writes `bucket/claudes.json`
   from `checksums.txt`, for Windows on Intel and ARM, and pushes it to
   [uvw/scoop-bucket](https://github.com/uvw/scoop-bucket) with
   `SCOOP_BUCKET_TOKEN`, a fine-grained token that can write only that
   repository's contents. It pushes nothing when the bucket already has that
   manifest. Without the token it prints the manifest, so you can check one by
   hand: `bash .github/workflows/hack/scoop.sh vX.Y.Z checksums.txt`.

The weekly Tool pins workflow opens an issue when komac, goreleaser, or syft has
a release newer than its pin ([contributing.md](contributing.md#checks)).

`hack/release-tokens.sh` sets all three up: it creates the tap, the bucket, and
the fork if they are missing, opens each token's page with its fields filled in,
checks the token you paste, and saves it as a secret of the `release`
environment ([Repository settings](#repository-settings)). When a token expires,
run it again with the secret's name, such as
`hack/release-tokens.sh WINGET_TOKEN`. Each token's name ends in the day it was
made, since GitHub refuses a name another of your tokens has. Revoke the old
token once the new secret is saved.

komac adds versions only to a package winget already has, so the first version
of `uvw.claudes` is submitted by hand, on any machine with komac:

```bash
GITHUB_TOKEN=<the winget token> komac new uvw.claudes --version X.Y.Z \
  --urls https://github.com/uvw/claudes/releases/download/vX.Y.Z/claudes_X.Y.Z_windows_amd64.zip \
         https://github.com/uvw/claudes/releases/download/vX.Y.Z/claudes_X.Y.Z_windows_arm64.zip
```

komac asks for the rest: publisher `uvw`, package name `claudes`, license MIT,
and the portable `claudes.exe` inside each zip, with the command alias
`claudes`. Microsoft reviews the first pull request by hand; the release job
handles every version after it.

## When it fails

- **The "Release pull request" job says the tag does not exist:** the ruleset
  for release tags refused it, and release-please made the draft anyway. Create
  the tag as an admin on the release pull request's merge commit, then run the
  release:

  ```bash
  sha=$(gh pr view <number> --json mergeCommit -q .mergeCommit.oid)
  gh api -X POST repos/uvw/claudes/git/refs -f ref=refs/tags/vX.Y.Z -f sha="$sha"
  gh workflow run release.yaml -f tag=vX.Y.Z
  ```

- **The "Release pull request" job says `RELEASE_PLEASE_TOKEN` is not set, or
  GitHub refuses it:** the secret is missing or expired. Renew it with
  `hack/release-tokens.sh RELEASE_PLEASE_TOKEN`, then run the workflow again:
  `gh workflow run release-please.yaml`. The workflow never falls back to
  `GITHUB_TOKEN`, which starts no checks on the pull request it opens.
- **A workflow failed before publish:** the draft and the tag exist, and nothing
  is published. Fix the workflow on `main` through a pull request, then rerun
  with `gh workflow run release.yaml -f tag=vX.Y.Z`. A rerun takes the workflows
  from `main` but everything else from the tag, such as `go.mod`,
  `.goreleaser.yaml`, and the scripts under `.github/workflows/hack/`. The
  publish job uploads with `--clobber`, so it replaces any partial upload.
- **The release should wait:** leave the request unanswered for up to 30 days,
  or reject it and run `gh workflow run release.yaml -f tag=vX.Y.Z` when it's
  time, unless a newer version is out by then, since Publish marks the release
  as the latest. Both release the same commit.
- **The fix is in the tagged code:** move on to the next version. Never delete,
  move, or reuse a tag: Go's module proxy and checksum database keep the first
  commit they saw under a version, and another one fails `go install` with a
  checksum error.

  1. Reject the release if it is waiting, and delete its draft but not its tag,
     so without `--cleanup-tag`: `gh release delete vX.Y.Z --yes`.
  2. Leave the `chore(main): release X.Y.Z` commit in place. release-please
     finds the last release by the manifest's version, and counts changes from
     that version's tag when the release is gone.
  3. Merge the fix as a `fix` pull request. release-please then proposes the
     next patch version, with only the changes since the tag. If X.Y.Z does
     harm, add `retract vX.Y.Z` to `go.mod` in the same pull request, so Go
     marks that version as retracted.
  4. Just before you merge that release pull request, say in its changelog entry
     and its release notes that X.Y.Z was never released and that this version
     holds its changes. No release page lists them otherwise.

  No release has needed these steps yet. They follow the code of release-please
  17.13.1, which the pinned action runs.

## Repository settings

These live in GitHub, not in files, and are all in place. Apply them again when
moving or recreating the repository.

1. **Ruleset for `main`:** it requires a pull request, allows squash merges
   only, blocks force-pushes and deletion, and requires the "CI (all green)" and
   "Pull request title" checks. Only GitHub Actions, app 15368, can report them,
   so no other token can post a passing one under the same name. It also
   requires CodeQL's results, and blocks a merge on an error alert or a security
   alert of high severity or higher.

   ```bash
   gh api -X POST repos/uvw/claudes/rulesets --input .github/rulesets/main.json
   ```

2. **Ruleset for release tags:** "release tags" covers `refs/tags/v*` and blocks
   creating, moving, deleting, and force-pushing a tag. A tag names the commit a
   release builds, and Go's module proxy serves every `v*` tag as a version, for
   good. The repository admin role can bypass it, to create a tag release-please
   could not ([When it fails](#when-it-fails)). release-please creates its tags
   through that bypass too, as `RELEASE_PLEASE_TOKEN` belongs to an admin.

   ```bash
   gh api -X POST repos/uvw/claudes/rulesets --input .github/rulesets/tags.json
   ```

3. **Merge settings:** allow auto-merge and squash merging only, and delete
   branches after merge. A squash commit takes the pull request's title, the one
   CI checks, even when the pull request has a single commit.

   ```bash
   gh repo edit uvw/claudes --enable-auto-merge --enable-squash-merge \
     --enable-merge-commit=false --enable-rebase-merge=false \
     --delete-branch-on-merge
   gh api -X PATCH repos/uvw/claudes \
     -f squash_merge_commit_title=PR_TITLE -f squash_merge_commit_message=PR_BODY
   ```

4. **Actions may open pull requests,** so release-please can open its own, with
   workflow tokens read-only by default:

   ```bash
   gh api -X PUT repos/uvw/claudes/actions/permissions/workflow \
     -f default_workflow_permissions=read -F can_approve_pull_request_reviews=true
   ```

   Every action must be pinned to a full commit SHA, or its workflow fails:

   ```bash
   gh api -X PUT repos/uvw/claudes/actions/permissions \
     -F enabled=true -f allowed_actions=all -F sha_pinning_required=true
   ```

5. **The `release` environment:** its deployment policy admits only the `main`
   branch. Tags are left out, since a workflow run on a tag uses the workflow
   files of that tag, and older ones publish without an approval. Every job that
   reads a release token runs in it: the release-please job and the changelog
   push in `release-please.yaml`, and publish, Homebrew, winget, and Scoop in
   `release.yaml`. A workflow dispatched from any other branch cannot publish or
   read the tokens.

   ```bash
   gh api -X PUT repos/uvw/claudes/environments/release \
     -F 'deployment_branch_policy[protected_branches]=false' \
     -F 'deployment_branch_policy[custom_branch_policies]=true'
   gh api -X POST repos/uvw/claudes/environments/release/deployment-branch-policies \
     -f name=main -f type=branch
   ```

   `RELEASE_PLEASE_TOKEN`, `HOMEBREW_TAP_TOKEN`, `WINGET_TOKEN`,
   `SCOOP_BUCKET_TOKEN`, and `COPILOT_TOKEN` are secrets of this environment,
   not of the repository. `RELEASE_PLEASE_TOKEN` is a fine-grained token for
   this repository with contents and pull requests read and write. With it,
   release-please opens and updates the release pull request as you, so its
   checks start without approval. `hack/release-tokens.sh` sets all five,
   skipping any already set; name a secret to renew it, such as
   `hack/release-tokens.sh RELEASE_PLEASE_TOKEN`. Each token lasts a year.

6. **The `release-approval` environment:** it asks you to approve each release,
   holds no secrets, and admits only `main`, for the same reason. Only the
   Approve job in `release.yaml` runs in it. GitHub asks for a review of every
   job that reaches an environment with reviewers, so a reviewer on `release`
   would mean several requests per release. Self-review stays allowed, since you
   both start the release and approve it.

   ```bash
   id=$(gh api users/uvw --jq .id)
   gh api -X PUT repos/uvw/claudes/environments/release-approval --input - <<EOF
   {"wait_timer":0,"prevent_self_review":false,
    "reviewers":[{"type":"User","id":$id}],
    "deployment_branch_policy":{"protected_branches":false,"custom_branch_policies":true}}
   EOF
   gh api -X POST repos/uvw/claudes/environments/release-approval/deployment-branch-policies \
     -f name=main -f type=branch
   ```

   GitHub creates an environment a job names but nobody set up, with no
   reviewer, so create this one before `release.yaml` names it. Check it with
   the first command, which prints `required_reviewers` and `branch_policy`:

   ```bash
   gh api repos/uvw/claudes/environments/release-approval --jq '.protection_rules[].type'
   gh api repos/uvw/claudes/environments/release-approval/deployment-branch-policies \
     --jq '.branch_policies[] | .type + " " + .name'
   ```

7. **Pages:** the website is on. The repository variable `PAGES_ENABLED` is
   `true`, so `.github/workflows/pages.yaml` pushes each build to the `gh-pages`
   branch, which Pages serves. To set it up again, set the variable, run the
   workflow once, and point Pages at the branch:

   ```bash
   gh variable set PAGES_ENABLED --body true -R uvw/claudes
   gh workflow run pages.yaml -R uvw/claudes
   gh run watch -R uvw/claudes   # wait for the Deploy job
   gh api -X POST repos/uvw/claudes/pages \
     -f 'source[branch]=gh-pages' -f 'source[path]=/'
   ```

   Each push to `main` that touches the site or the docs publishes it. The docs
   there follow `main`, so they can describe a change, and the changelog a
   version, that is not released yet. `gh variable delete PAGES_ENABLED` stops
   further updates, and `gh api -X DELETE repos/uvw/claudes/pages` takes the
   site down.

8. **Releases:** immutable releases are on
   (`gh api -X PUT repos/uvw/claudes/immutable-releases`).
9. **Security:** private vulnerability reporting, Dependabot alerts and security
   updates, secret scanning, and push protection are on. Code scanning's default
   setup stays off, since `security.yaml` runs CodeQL itself.
