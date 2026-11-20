R=release-lab; D=/home/labuser/work/day-54
cd $D/$R
[ -x release/changelog.sh ] || { echo "release/changelog.sh must exist and be executable"; exit 1; }
[ -z "$(git status --porcelain release/changelog.sh)" ] || { echo "commit release/changelog.sh"; exit 1; }
git fetch -q origin; git diff --quiet origin/main -- release/changelog.sh 2>/dev/null || { echo "push your commit to origin main"; exit 1; }
S=$(readlink -f release/changelog.sh); T=$(mktemp -d); trap 'rm -rf $T' EXIT
cat > $T/ref.py <<'PY'
import subprocess, re, sys
version, frm = sys.argv[1], sys.argv[2]
def git(*a): return subprocess.run(["git", *a], capture_output=True, text=True).stdout
if not frm:
    tags = git("tag", "--sort=-v:refname", "--list", "v[0-9]*").split()
    frm = tags[0] if tags else ""
rng = [frm + "..HEAD"] if frm else ["HEAD"]
raw = git("log", "--reverse", "--format=%h%x1f%B%x1e", "--abbrev=7", *rng)
sec = {"b": [], "f": [], "x": []}
for rec in raw.split("\x1e"):
    if not rec.strip(): continue
    h, msg = rec.strip("\n").split("\x1f", 1)
    subj = msg.split("\n")[0]
    m = re.match(r"^([a-z]+)(?:\(([^)]*)\))?(!)?: (.*)$", subj)
    if not m: continue
    typ, scope, bang, desc = m.groups()
    item = ("**%s:** " % scope if scope else "") + desc + " (%s)" % h
    if bang or re.search(r"^BREAKING CHANGE:", msg, re.M): sec["b"].append(item)
    elif typ == "feat": sec["f"].append(item)
    elif typ == "fix": sec["x"].append(item)
out = ["## " + version]
for k, title in (("b", "Breaking changes"), ("f", "Features"), ("x", "Fixes")):
    if sec[k]: out.append("### " + title + "\n" + "\n".join("- " + i for i in sec[k]))
print("\n\n".join(out))
PY
export GIT_AUTHOR_NAME=T GIT_AUTHOR_EMAIL=t@l GIT_COMMITTER_NAME=T GIT_COMMITTER_EMAIL=t@l
check() { # name from_arg ; commits on stdin
  local name=$1 frm=$2; local r=$T/$name; rm -rf $r; git init -q $r; (cd $r; local n=0
    while IFS= read -r line; do
      case "$line" in "tag "*) git tag "${line#tag }";; *) n=$((n+1)); export GIT_COMMITTER_DATE="2026-02-01T10:00:0${n}Z" GIT_AUTHOR_DATE="2026-02-01T10:00:0${n}Z"; echo $n >> f; git add f; git commit -q -m "$(printf '%b' "$line")";; esac
    done)
  want=$(cd $r && python3 $T/ref.py 9.9.9 "$frm"); got=$(cd $r && timeout 5 bash $S 9.9.9 "$frm" 2>&1)
  [ "$got" = "$want" ] || { echo "scenario '$name' differs."; echo "--- expected"; echo "$want"; echo "--- got"; echo "$got"; exit 1; }; }
check mixed v1.0.0 <<'EOF'
chore: start
tag v1.0.0
feat(search): add fuzzy matching
fix: return 404 for unknown id
docs: update the readme
refactor(api)!: rename items
feat: plain feature
fix(core): handle nulls
EOF
check onlyfixes "" <<'EOF'
feat: before
tag v1.0.0
fix: one
chore: two
fix(x): three
EOF
check footer v1.0.0 <<'EOF'
chore: start
tag v1.0.0
fix: tweak\n\nBREAKING CHANGE: output format changed
feat: shiny
EOF
check notag "" <<'EOF'
feat: first
fix: second
perf: faster
EOF
check explicitfrom v1.0.0 <<'EOF'
feat: a
tag v1.0.0
fix: b
tag v1.1.0
feat: c
EOF
check lookalike "" <<'EOF'
chore: start
feature: not a feat
fixture: not a fix
fixup! squash me
feat: real feature
fix: real fix
EOF
cd $D/$R; git fetch -q --tags origin
want=$(python3 $T/ref.py 2.0.0 v1.2.0); got=$(bash release/changelog.sh 2.0.0 v1.2.0 2>&1)
[ "$got" = "$want" ] || { echo "the real repository gives different notes."; echo "--- expected"; echo "$want"; echo "--- got"; echo "$got"; exit 1; }
