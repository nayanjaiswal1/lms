R=release-lab; D=/home/labuser/work/day-54
cd $D/$R
[ -x release/next-version.sh ] || { echo "release/next-version.sh must exist and be executable"; exit 1; }
[ -z "$(git status --porcelain release/next-version.sh)" ] || { echo "commit release/next-version.sh"; exit 1; }
git fetch -q origin; git diff --quiet origin/main -- release/next-version.sh 2>/dev/null || { echo "push your commit to origin main"; exit 1; }
S=$(readlink -f release/next-version.sh); T=$(mktemp -d); trap 'rm -rf $T' EXIT
export GIT_AUTHOR_NAME=T GIT_AUTHOR_EMAIL=t@l GIT_COMMITTER_NAME=T GIT_COMMITTER_EMAIL=t@l
scenario() { # name expected_output expected_rc ; stdin lines: "tag X" or a commit message (use \n for newlines)
  local name=$1 want=$2 wrc=$3; local r=$T/$name; rm -rf $r; git init -q $r; (cd $r; local n=0
    while IFS= read -r line; do
      case "$line" in "tag "*) git tag "${line#tag }";; *) n=$((n+1)); export GIT_COMMITTER_DATE="2026-02-01T10:00:0${n}Z" GIT_AUTHOR_DATE="2026-02-01T10:00:0${n}Z"; echo $n >> f; git add f; git commit -q -m "$(printf '%b' "$line")";; esac
    done)
  got=$(cd $r && timeout 5 bash $S 2>/dev/null); rc=$?
  [ "$got" = "$want" ] && [ $rc = $wrc ] || { echo "scenario '$name': expected output '$want' with exit $wrc, got '$got' with exit $rc"; exit 1; }; }
scenario patch 1.2.1 0 <<'EOF'
feat: start
tag v1.2.0
fix: a bug
docs: words
EOF
scenario minor 1.3.0 0 <<'EOF'
chore: start
tag v1.2.0
fix: a bug
feat(ui): a button
EOF
scenario major-bang 2.0.0 0 <<'EOF'
chore: start
tag v1.2.3
feat: x
fix(api)!: change the answer
EOF
scenario major-footer 2.0.0 0 <<'EOF'
chore: start
tag v1.2.3
fix: x\n\nBREAKING CHANGE: the format changed
EOF
scenario nothing "" 3 <<'EOF'
chore: start
tag v1.2.0
chore: tidy
docs: more words
EOF
scenario notag 0.1.0 0 <<'EOF'
feat: first
fix: second
EOF
scenario versionsort 1.10.1 0 <<'EOF'
chore: start
tag v1.9.0
chore: middle
tag v1.10.0
fix: late
EOF
scenario fakebang 1.3.0 0 <<'EOF'
chore: start
tag v1.2.0
feat: support a!: marker in text
EOF
scenario latertag 1.11.0 0 <<'EOF'
chore: start
tag v1.10.0
feat: x
tag v1.9.1
fix: y
EOF
cd $D/$R; [ "$(bash release/next-version.sh)" = 2.0.0 ] || { echo "on the real repository (v1.2.0 plus a breaking commit) the answer should be 2.0.0"; exit 1; }
