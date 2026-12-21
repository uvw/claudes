#!/usr/bin/env bash
# Decides whether a change needs CI's slow jobs, the ones that build, test, or
# lint the Go code, and writes code=true or code=false to GITHUB_OUTPUT. It
# answers false only when every file the change touches is on the list below, so
# a new file, an empty change, and a change it cannot read all run every job.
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
# and a test in internal/layout look for them everywhere. ci.yaml's other jobs
# run on every change.
no_code=(
  '(README|AGENTS|CLAUDE)\.md'
  'docs/([^/]+/)*[^/]+\.md'
  'docs/demo/(demo\.(gif|tape)|setup\.sh)'
  'hack/(demo|release-tokens)\.sh'
  'tools/(package(-lock)?\.json|\.nvmrc)'
  '\.(prettierrc|markdownlint|markdownlint-cli2)\.yaml|\.prettierignore'
  '\.github/(ISSUE_TEMPLATE/[^/]+\.yml|rulesets/[^/]+\.json)'
  '\.github/release-notes/(package(-lock)?\.json|prompt\.md|testdata/([^/]+\.(json|md|txt)|version))'
  '\.github/(dependabot\.yaml|pull_request_template\.md|release-please-(config|manifest)\.json)'
  '\.github/workflows/(compat|fuzz|pr-title|release|release-please|security|tool-pins)\.yaml'
  '\.github/workflows/hack/(compat-(issue|live)|format-changelog|fuzz(-issue)?|homebrew|release-notes|release-pr-push|scoop|tool-pins(-failed)?|winget)\.sh'
)

# needs_code reads file names on stdin, and succeeds unless all are on the list.
needs_code() {
  local files pattern
  files=$(cat)
  pattern=$(
    IFS='|'
    echo "${no_code[*]}"
  )
  [[ -z $files ]] || grep -qvE "^($pattern)$" <<<"$files"
}

# A branch in this repository needs write access, so a fork cannot pass for
# release-please by naming its branch the same.
release_pr() {
  [[ $EVENT == pull_request && $HEAD_REF == release-please--* && $HEAD_REPO == "$GITHUB_REPOSITORY" ]]
}

code() {
  local base files
  # Merging this pull request starts a release.
  if release_pr; then
    echo true
    return
  fi
  case $EVENT in
  # The merge commit's first parent is the base branch.
  pull_request) base=HEAD^1 ;;
  push) base=$BEFORE ;;
  *) base= ;;
  esac
  # --no-renames lists a moved file's old name as well as its new one.
  if [[ -n $base ]] && files=$(git diff --name-only --no-renames "$base" HEAD) &&
    ! needs_code <<<"$files"; then
    echo false
  else
    echo true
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
    echo "::error::changes.sh test: $3 gave code=$2, want $1" >&2
    exit 1
  }
  echo "ok   code=$2 for $3"
}

selftest() {
  local GITHUB_REPOSITORY=uvw/claudes EVENT HEAD_REF HEAD_REPO BEFORE
  local c name want got files
  local cases=(
    "true|internal/cli/root.go"
    "true|docs/guide.md internal/cli/root.go"
    "true|skills/claudes/SKILL.md"
    "true|docs/third-party-notices.txt"
    "true|docs/demo/main.go"
    "true|install/install.sh"
    "true|hack/notices.go"
    "true|go.mod"
    "true|tools/go.sum"
    "true|.goreleaser.yaml"
    "true|.golangci.yaml"
    "true|.gitattributes"
    "true|.github/workflows/ci.yaml"
    "true|.github/workflows/hack/changes.sh"
    "true|.github/workflows/hack/smoke.sh"
    "true|.github/workflows/hack/new.sh"
    "true|.github/release-notes/main.go"
    "true|.github/release-notes/testdata/main.go"
    "true|a-new-file"
    "true|"
    "false|README.md docs/guide.md docs/release-notes/v1.0.0.md"
    "false|docs/changelog.md .github/release-please-manifest.json"
    "false|tools/package.json tools/package-lock.json"
    "false|.github/workflows/release.yaml .github/workflows/hack/homebrew.sh"
    "false|.github/release-notes/prompt.md .github/release-notes/testdata/version"
    "false|.github/rulesets/main.json .github/ISSUE_TEMPLATE/config.yml"
  )
  for c in "${cases[@]}"; do
    want=${c%%|*}
    files=${c#*|}
    if needs_code <<<"${files// /$'\n'}"; then got=true; else got=false; fi
    expect "$want" "$got" "files: ${files:-none}"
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
    "false|a pull request with only docs|pull_request|fix/x|uvw/claudes|"
    "true|the release pull request|pull_request|release-please--branches--main|uvw/claudes|"
    "false|a fork's branch named like the release's|pull_request|release-please--x|someone/claudes|"
    "false|a push with only docs|push|||HEAD^1"
    "true|a push whose previous commit is gone|push|||0123456789012345678901234567890123456789"
    "true|the first push of a branch|push|||0000000000000000000000000000000000000000"
    "true|a run by hand|workflow_dispatch|||"
  )
  for c in "${cases[@]}"; do
    IFS='|' read -r want name EVENT HEAD_REF HEAD_REPO BEFORE <<<"$c"
    expect "$want" "$(code 2>/dev/null)" "$name"
  done
  git mv main.go docs/main.md
  "${commit[@]}" -m move
  EVENT=push HEAD_REF='' HEAD_REPO='' BEFORE=HEAD^1
  expect true "$(code)" "a push that moves code into docs"
  echo "All changes tests passed"
}

case ${1:-} in
'')
  answer=$(code)
  echo "code=$answer" | tee -a "$GITHUB_OUTPUT"
  settle
  ;;
test) selftest ;;
*)
  echo "usage: changes.sh [test]" >&2
  exit 2
  ;;
esac
