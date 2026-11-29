#!/usr/bin/env bash
#
# Releases the dev branch to main. Only a person runs this. AI agents must
# never run it.
#
# It requires a clean dev branch that main can fast-forward to, runs every
# check and the Docker build, lists the commits being released, and asks
# for confirmation. Then it pushes dev and moves main to the same commit,
# so main only ever points to code that passed the checks.

set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

SOURCE_BRANCH="dev"
TARGET_BRANCH="main"
REMOTE="origin"

main() {
  cd "$ROOT_DIR"
  require_source_branch
  require_clean_tree

  git fetch "$REMOTE"
  require_fast_forward
  require_commits_to_release

  "$ROOT_DIR/scripts/check.sh"
  require_docker
  docker build --tag calculator-fullstack "$ROOT_DIR"

  show_release
  confirm_release
  release
}

require_source_branch() {
  local current
  current="$(git branch --show-current)"
  if [ "$current" != "$SOURCE_BRANCH" ]; then
    fail "Run this from the $SOURCE_BRANCH branch. The current branch is $current."
  fi
}

require_clean_tree() {
  if [ -n "$(git status --porcelain)" ]; then
    fail "There are uncommitted changes. Commit or stash them before releasing."
  fi
}

require_fast_forward() {
  if ! git merge-base --is-ancestor "$REMOTE/$TARGET_BRANCH" "$SOURCE_BRANCH"; then
    fail "$TARGET_BRANCH has commits that are not in $SOURCE_BRANCH. Bring them into $SOURCE_BRANCH first."
  fi
}

require_commits_to_release() {
  if [ -z "$(git log --oneline "$REMOTE/$TARGET_BRANCH..$SOURCE_BRANCH")" ]; then
    echo "Nothing to release. $TARGET_BRANCH already matches $SOURCE_BRANCH."
    exit 0
  fi
}

show_release() {
  echo
  echo "Commits going to $TARGET_BRANCH:"
  git log --oneline "$REMOTE/$TARGET_BRANCH..$SOURCE_BRANCH"
  echo
}

confirm_release() {
  local answer
  read -r -p "Type 'release' to push these commits to $TARGET_BRANCH: " answer
  if [ "$answer" != "release" ]; then
    fail "Release cancelled."
  fi
}

release() {
  git push "$REMOTE" "$SOURCE_BRANCH"
  git push "$REMOTE" "$SOURCE_BRANCH:$TARGET_BRANCH"
  git fetch "$REMOTE" "$TARGET_BRANCH:$TARGET_BRANCH"
  echo "Released. $TARGET_BRANCH is now at $(git rev-parse --short "$TARGET_BRANCH")."
}

main "$@"
