#!/usr/bin/env bash
# scripts/content-sync.sh — put the private content (github.com/nayanjaiswal1/lms-content) into this checkout.
# Course bundles, lab blocks, lab images, the lab-block fixture and the cheat data live there, not in this public
# repo; their paths here are git-ignored. Run it before anything that reads them (backend tests, mf, coursegen,
# lab-image scripts, db-seed-courses.sh, e2e). Idempotent: the paths are replaced wholesale, so edits made here are
# lost: edit in lms-content. See docs/content-repo.md.
#
#   bash scripts/content-sync.sh
#
# LMS_CONTENT_KEY_FILE   read-only deploy key (CI: the LMS_CONTENT_DEPLOY_KEY secret); without it git uses your own login
# LMS_CONTENT_REF        branch or tag to fetch (default master); a PR here that needs a content change points it at the PR branch
# LMS_CONTENT_LOCAL      copy from this lms-content working tree instead of cloning (offline / uncommitted content edits)
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

# Paths owned by lms-content (same layout there). Keep in sync with .gitignore and docs/content-repo.md.
paths=(content lab-images backend/db/fixtures/lab-blocks.generated.sql scripts/cheats)

src="${LMS_CONTENT_LOCAL:-}"
if [[ -z "$src" ]]; then
  tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
  src="$tmp/lms-content"
  if [[ -n "${LMS_CONTENT_KEY_FILE:-}" ]]; then
    url="git@github.com:nayanjaiswal1/lms-content.git"
    export GIT_SSH_COMMAND="ssh -i $LMS_CONTENT_KEY_FILE -o IdentitiesOnly=yes -o UserKnownHostsFile=$PWD/scripts/github_known_hosts"
  else
    url="https://github.com/nayanjaiswal1/lms-content.git"
  fi
  git clone -q --depth 1 --branch "${LMS_CONTENT_REF:-master}" "$url" "$src"
fi

for p in "${paths[@]}"; do
  [[ -e "$src/$p" ]] || { echo "content-sync: $p is missing from the content repo" >&2; exit 1; }
  rm -rf "$p"
  mkdir -p "$(dirname "$p")"
  cp -a "$src/$p" "$p"
done
echo "content-sync: ${paths[*]} from ${LMS_CONTENT_LOCAL:-lms-content@${LMS_CONTENT_REF:-master}}"
