#!/usr/bin/env bash
# Decides which of CI's jobs a change needs, and writes two answers to
# GITHUB_OUTPUT:
#
#   code=true|false  the slow jobs, which build, test, or lint the Go code. It is
#                    false only when every file the change touches is on the
#                    no_code list below, so a new file runs them.
#   site=true|false  the website's job. It is true when a file on the
#                    site_inputs list changes.
#
# Both are true for an empty change and for one it cannot read.
#
# Usage: .github/workflows/hack/changes.sh        in ci.yaml's changes job, with
#                                                 the checkout's history
#        .github/workflows/hack/changes.sh test   checks the answers it gives
# Env: EVENT, BEFORE (a push's previous commit), HEAD_REF and HEAD_REPO (a pull
#      request's branch and its repository), and GITHUB_REPOSITORY.
set -euo pipefail

# Files no slow job reads. The Go tests read skills/claudes/SKILL.md, the smoke
# job runs install/, and the notices check reads docs/third-party-notices.txt,
# so none of those belongs here. Neither does a .go file, wherever it is: gofmt
# and a test in internal/layout look for them everywhere. site/go.mod is left out
# too, since it keeps the website out of the claudes module. ci.yaml's other jobs
# run on every change.
no_code=(
  '(README|AGENTS|CLAUDE)\.md'
  'docs/([^/]+/)*[^/]+\.md'
  'docs/demo/(demo\.(gif|tape)|setup\.sh)'
  'hack/(demo|release-tokens)\.sh'
  'site/([^/]+/)*[^/]*\.(astro|css|json|mjs|png|py|svg|ts|txt|woff|gitignore|npmrc|nojekyll)'
  'tools/(package(-lock)?\.json|\.nvmrc)'
  '\.(prettierrc|markdownlint|markdownlint-cli2)\.yaml|\.prettierignore'
  '\.github/(ISSUE_TEMPLATE/[^/]+\.yml|rulesets/[^/]+\.json)'
  '\.github/release-notes/(package(-lock)?\.json|prompt\.md|testdata/([^/]+\.(json|md|txt)|version))'
  '\.github/(dependabot\.yaml|pull_request_template\.md|release-please-(config|manifest)\.json)'
  '\.github/workflows/(compat|fuzz|pages|pr-title|release|release-please|security|tool-pins)\.yaml'
  '\.github/workflows/hack/(compat-(issue|live)|format-changelog|fuzz(-issue)?|homebrew|release-notes|release-pr-push|scoop|tool-pins(-failed)?|winget)\.sh'
)

# Files the website is built from, and the two that decide whether CI builds it.
# The docs it publishes link only into docs/ and to the README, and the build
# checks those links.
site_inputs=(
  '(site|docs)/.*'
  'README\.md'
  'internal/compat/compat\.go'
  'tools/\.nvmrc'
  '\.github/workflows/(ci\.yaml|hack/changes\.sh)'
)

# any_of prints its arguments as one pattern that matches a whole line.
any_of() {
  local IFS='|'
  echo "^($*)$"
}

# needs_code and needs_site read file names on stdin. No names means the change
# is empty or could not be read, which needs both.
needs_code() {
  local files
  files=$(cat)
  [[ -z $files ]] || grep -qvE "$(any_of "${no_code[@]}")" <<<"$files"
}

needs_site() {
  local files
  files=$(cat)
  [[ -z $files ]] || grep -qE "$(any_of "${site_inputs[@]}")" <<<"$files"
}

# A branch in this repository needs write access, so a fork cannot pass for
# release-please by naming its branch the same.
release_pr() {
  [[ $EVENT == pull_request && $HEAD_REF == release-please--* && $HEAD_REPO == "$GITHUB_REPOSITORY" ]]
}

# changed_files prints the files the change touches, or nothing when it cannot
# tell.
changed_files() {
  local base files
  case $EVENT in
  # The merge commit's first parent is the base branch.
  pull_request) base=HEAD^1 ;;
  push) base=$BEFORE ;;
  *) return 0 ;;
  esac
  # --no-renames lists a moved file's old name as well as its new one.
  files=$(git diff --name-only --no-renames "$base" HEAD) || return 0
  echo "$files"
}

# answers_for reads file names on stdin and prints both answers.
answers_for() {
  local files code=false site=false
  files=$(cat)
  if needs_code <<<"$files"; then code=true; fi
  if needs_site <<<"$files"; then site=true; fi
  echo "code=$code site=$site"
}

answers() {
  # Merging this pull request starts a release, and it edits the changelog the
  # website publishes.
  if release_pr; then
    echo "code=true site=true"
  else
    changed_files | answers_for
  fi
}

# release-please rewrites its pull request on every push to main, and its
# workflow then pushes the formatted changelog and the release notes, one to two
# minutes later, which cancels this run. Waiting here keeps the slow jobs from
# starting for nothing. When no second push comes, they start after the wait.
settle() {
  release_pr && [[ $(git log -1 --format=%s HEAD^2) == "chore(main): release "* ]] || return 0
  echo "Waiting two minutes for the formatted changelog and the release notes"
  sleep 120
}

expect() {
  [[ $1 == "$2" ]] || {
    echo "::error::changes.sh test: $3 gave $2, want $1" >&2
    exit 1
  }
  echo "ok   $2 for $3"
}

selftest() {
  local GITHUB_REPOSITORY=uvw/claudes EVENT HEAD_REF HEAD_REPO BEFORE
  local c name code site files
  local cases=(
    "true|false|internal/cli/root.go"
    "true|true|internal/compat/compat.go"
    "true|false|internal/compat/compat_test.go"
    "true|true|docs/guide.md internal/cli/root.go"
    "true|false|skills/claudes/SKILL.md"
    "true|true|docs/third-party-notices.txt"
    "true|true|docs/demo/main.go"
    "true|false|install/install.sh"
    "true|false|hack/notices.go"
    "true|false|go.mod"
    "true|false|tools/go.sum"
    "true|false|.goreleaser.yaml"
    "true|false|.golangci.yaml"
    "true|false|.gitattributes"
    "true|true|.github/workflows/ci.yaml"
    "true|true|.github/workflows/hack/changes.sh"
    "true|false|.github/workflows/hack/smoke.sh"
    "true|false|.github/workflows/hack/new.sh"
    "true|false|.github/release-notes/main.go"
    "true|false|.github/release-notes/testdata/main.go"
    "true|true|site/go.mod"
    "true|true|site/src/main.go"
    "true|true|site/new.sh"
    "true|false|a-new-file"
    "true|true|"
    "false|true|README.md docs/guide.md docs/release-notes/v1.0.0.md"
    "false|true|docs/changelog.md .github/release-please-manifest.json"
    "false|false|tools/package.json tools/package-lock.json"
    "false|true|tools/.nvmrc"
    "true|true|internal/cli/root.go README.md"
    "false|false|AGENTS.md .github/workflows/pages.yaml"
    "true|false|internal/site/docs/README.md.go"
    "false|true|site/package-lock.json site/astro.config.mjs site/.npmrc site/public/.nojekyll"
    "false|true|site/src/pages/index.astro site/src/fonts/cell-mono-400.woff site/hack/fonts.py"
    "false|true|docs/guide.md site/src/pages.ts .github/workflows/pages.yaml"
    "false|false|.github/workflows/release.yaml .github/workflows/hack/homebrew.sh"
    "false|false|.github/release-notes/prompt.md .github/release-notes/testdata/version"
    "false|false|.github/rulesets/main.json .github/ISSUE_TEMPLATE/config.yml"
  )
  for c in "${cases[@]}"; do
    IFS='|' read -r code site files <<<"$c"
    expect "code=$code site=$site" "$(answers_for <<<"${files// /$'\n'}")" "files: ${files:-none}"
  done

  # A real history: a commit that changes only docs, then one that moves code
  # into docs.
  work=$(mktemp -d)
  trap 'rm -rf "$work"' EXIT
  cd "$work"
  git init -q
  local commit=(git -c user.name=test -c user.email=test@example.com -c commit.gpgsign=false commit -q)
  mkdir docs
  echo one >docs/guide.md
  echo code >main.go
  git add .
  "${commit[@]}" -m base
  echo two >docs/guide.md
  git add .
  "${commit[@]}" -m docs
  cases=(
    "false|true|a pull request with only docs|pull_request|fix/x|uvw/claudes|"
    "true|true|the release pull request|pull_request|release-please--branches--main|uvw/claudes|"
    "false|true|a fork's branch named like the release's|pull_request|release-please--x|someone/claudes|"
    "false|true|a push with only docs|push|||HEAD^1"
    "true|true|a push whose previous commit is gone|push|||0123456789012345678901234567890123456789"
    "true|true|the first push of a branch|push|||0000000000000000000000000000000000000000"
    "true|true|a run by hand|workflow_dispatch|||"
  )
  for c in "${cases[@]}"; do
    IFS='|' read -r code site name EVENT HEAD_REF HEAD_REPO BEFORE <<<"$c"
    expect "code=$code site=$site" "$(answers 2>/dev/null)" "$name"
  done
  git mv main.go docs/main.md
  "${commit[@]}" -m move
  EVENT=push HEAD_REF='' HEAD_REPO='' BEFORE=HEAD^1
  expect "code=true site=true" "$(answers)" "a push that moves code into docs"
  echo code >other.go
  git add .
  "${commit[@]}" -m code
  expect "code=true site=false" "$(answers)" "a push with only code"
  echo "All changes tests passed"
}

case ${1:-} in
'')
  answer=$(answers)
  # One answer on each line.
  echo "${answer// /$'\n'}" | tee -a "$GITHUB_OUTPUT"
  settle
  ;;
test) selftest ;;
*)
  echo "usage: changes.sh [test]" >&2
  exit 2
  ;;
esac
