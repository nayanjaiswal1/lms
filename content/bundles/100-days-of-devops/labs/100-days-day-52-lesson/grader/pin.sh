R=secure-pipe; D=/home/labuser/work/day-52
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
bad=0
for f in .gitea/workflows/*.yml; do
  while IFS= read -r u; do
    case "$u" in ./*) continue;; esac
    repo=${u%@*}; ref=${u#*@}
    [[ "$ref" =~ ^[0-9a-f]{40}$ ]] || { echo "$f: '$u' is not pinned to a full 40 character commit SHA"; bad=1; continue; }
    want=$(git ls-remote http://127.0.0.1:3300/$repo.git "refs/tags/v4" | cut -f1)
    [ "$ref" = "$want" ] || { echo "$f: '$u' is not the commit of tag v4 of $repo"; bad=1; }
  done < <(python3 -c '
import sys, yaml
d = yaml.safe_load(open(sys.argv[1]))
for j in (d.get("jobs") or {}).values():
    if j.get("uses"): print(j["uses"])
    for s in j.get("steps") or []:
        if s.get("uses"): print(s["uses"])
' $f)
done
[ $bad = 0 ] || exit 1
grep -qE 'uses:[[:space:]]*actions/checkout@[0-9a-f]{40}' .gitea/workflows/build.yml || { echo "build.yml must still check the code out with actions/checkout"; exit 1; }
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("build.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green build.yml run for the latest commit: push and wait (ci-status secure-pipe)"; exit 1; }
