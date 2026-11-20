R=release-lab; D=/home/labuser/work/day-54
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
python3 - <<'PY' || exit 1
import yaml, sys
try: d = yaml.safe_load(open(".gitea/workflows/release.yml"))
except Exception: print("cannot read .gitea/workflows/release.yml"); sys.exit(1)
on = d.get(True, d.get("on", {}))
tags = (on.get("push") or {}).get("tags") if isinstance(on, dict) else None
if not tags or not any(str(t).startswith("v") for t in ([tags] if isinstance(tags, str) else tags)): print("trigger on push of tags matching v*"); sys.exit(1)
perm = d.get("permissions") or (d.get("jobs", {}).get("release") or {}).get("permissions") or {}
if perm.get("contents") != "write": print("permissions: contents: write is required to create a release"); sys.exit(1)
txt = open(".gitea/workflows/release.yml").read()
if "changelog.sh" not in txt or "fetch-depth" not in txt: print("the job must check out the full history and call release/changelog.sh"); sys.exit(1)
import re
rj = (d.get("jobs") or {}).get("release") or {}
run = re.sub(r"(^|\s)#.*", "", " ".join(str(x.get("run", "")) for x in rj.get("steps", [])))
if not all(w in run for w in ("changelog.sh", "curl", "/releases")): print("the release job must run release/changelog.sh and create the release with curl through the API (/releases)"); sys.exit(1)
PY
git fetch -q origin --tags --force; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commits to origin main"; exit 1; }
[ "$(git rev-parse 'v2.0.0^{commit}' 2>/dev/null)" = "$(git rev-parse HEAD)" ] || { echo "tag v2.0.0 must point at the current commit and be pushed"; exit 1; }
ci-curl -sf http://127.0.0.1:3300/api/v1/repos/student/$R/releases/tags/v2.0.0 >/dev/null || { echo "release v2.0.0 does not exist yet: wait for the run or check ci-status release-lab"; exit 1; }
# Proof the PIPELINE makes releases: push a copy of your repo plus a brand-new tag to a throwaway repo and
# wait for ITS run. A release made by hand in release-lab cannot appear there.
U=http://127.0.0.1:3300; X=probe-$(date +%s)-$RANDOM; T=$(mktemp -d)
trap 'ci-curl -s -X DELETE $U/api/v1/repos/student/$X >/dev/null 2>&1; rm -rf $T' EXIT
ci-curl -sf -H 'Content-Type: application/json' -X POST $U/api/v1/user/repos -d "{\"name\":\"$X\",\"default_branch\":\"main\"}" >/dev/null || { echo "verifier: cannot create the throwaway repo"; exit 1; }
git clone -q "$D/$R" $T/w && cd $T/w || exit 1
git fetch -q origin --tags --force
git tag -l 'v[0-9]*' --points-at HEAD | xargs -r git tag -d >/dev/null
PV=7.$RANDOM.$((RANDOM+1)); TAG=v$PV
echo "$PV" > probe.txt; git add probe.txt; git commit -qm "feat: probe $PV"; git tag $TAG
PREV=$(git describe --tags --abbrev=0 --match 'v[0-9]*' "$TAG^" 2>/dev/null || true)
want=$(bash release/changelog.sh "$PV" "$PREV")
git remote add probe $U/student/$X.git
git push -q probe HEAD:refs/heads/main || { echo "verifier: cannot push the throwaway repo"; exit 1; }
OLD=$(git tag -l 'v[0-9]*' | grep -vx "$TAG" | sed 's#^#refs/tags/#'); [ -z "$OLD" ] || git push -q probe $OLD
sleep 1; git push -q probe refs/tags/$TAG || { echo "verifier: cannot push the tag"; exit 1; }
sleep 3
ci-wait $X 90 || { echo "the release workflow did not finish for the new tag $TAG"; exit 1; }
ci-latest $X | jq -e '[.runs[]|select(.path|test("release.yml"))]|length>=1 and all(.[]; .conclusion=="success")' >/dev/null || { echo "the release workflow failed or did not run for the new tag $TAG (a copy of your repo): it must work for any tag"; exit 1; }
REL=$(ci-curl -sf $U/api/v1/repos/student/$X/releases/tags/$TAG) || { echo "pushing the new tag $TAG created no release: the pipeline must create it from the tag"; exit 1; }
[ "$(echo "$REL" | jq -r .body)" = "$want" ] || { echo "the release notes differ from release/changelog.sh $PV $PREV."; echo "--- release body"; echo "$REL" | jq -r .body; echo "--- expected"; echo "$want"; exit 1; }
exit 0
