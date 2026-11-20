R=pkg-lab; D=/home/labuser/work/day-51
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
python3 - <<'PY' || exit 1
import yaml, sys
try: d = yaml.safe_load(open(".gitea/workflows/pipeline.yml"))
except Exception: print("cannot read .gitea/workflows/pipeline.yml"); sys.exit(1)
p = (d.get("jobs") or {}).get("publish")
if not p: print("job publish is required"); sys.exit(1)
n = p.get("needs", []); n = [n] if isinstance(n, str) else n
if "build" not in n: print("publish must declare needs: build"); sys.exit(1)
c = str(p.get("if", ""))
if "github.ref" not in c or "github.event_name" not in c: print("publish must run only for a push to main: if: github.ref == 'refs/heads/main' && github.event_name == 'push'"); sys.exit(1)
perm = p.get("permissions") or d.get("permissions") or {}
if perm.get("contents") != "write": print("publish needs permissions: contents: write"); sys.exit(1)
steps = p.get("steps") or []
if not any(str(s.get("uses", "")).startswith("actions/download-artifact") for s in steps): print("publish must download the artifact dist with actions/download-artifact"); sys.exit(1)
import re
run = re.sub(r"(^|\s)#.*", "", " ".join(str(x.get("run", "")) for x in steps))
if "secrets.GITHUB_TOKEN" not in str(steps) or "/releases" not in run or "curl" not in run: print("publish must create the release with curl through the API (/releases) using ${{ secrets.GITHUB_TOKEN }}"); sys.exit(1)
PY
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
V=$(cat VERSION)
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("pipeline.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green pipeline.yml run for the latest commit: push and wait"; exit 1; }
# Proof the JOB makes the release: push a fresh, unseen version of a copy of your repo to a throwaway repo
# and wait for ITS run. A release you made by hand in pkg-lab cannot appear there.
U=http://127.0.0.1:3300; X=probe-$(date +%s)-$RANDOM; T=$(mktemp -d)
trap 'ci-curl -s -X DELETE $U/api/v1/repos/student/$X >/dev/null 2>&1; rm -rf $T' EXIT
ci-curl -sf -H 'Content-Type: application/json' -X POST $U/api/v1/user/repos -d "{\"name\":\"$X\",\"default_branch\":\"main\"}" >/dev/null || { echo "verifier: cannot create the throwaway repo"; exit 1; }
git clone -q "$D/$R" $T/w && cd $T/w || exit 1
PV=8.$RANDOM.$((RANDOM+1)); echo $PV > VERSION; git commit -qam "probe: version $PV"
git remote set-url origin $U/student/$X.git; git push -q origin HEAD:main || { echo "verifier: cannot push the throwaway repo"; exit 1; }
ci-wait $X 90 || { echo "the pipeline did not finish for a fresh push (a copy of your repo)"; exit 1; }
J=$(ci-latest $X)
echo "$J" | jq -e '[.runs[]|select(.path|test("pipeline.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "the pipeline failed on a fresh version $PV: it must work for any VERSION, not just yours"; exit 1; }
echo "$J" | jq -e '[.runs[].jobs[]|select(.name=="publish")]|length>=1 and any(.[]; .conclusion=="success")' >/dev/null || { echo "the publish job did not run on a push to main"; exit 1; }
REL=$(ci-curl -sf $U/api/v1/repos/student/$X/releases/tags/v$PV) || { echo "a fresh push of version $PV created no release v$PV: the publish job must create it from VERSION"; exit 1; }
echo "$REL" | jq -e --arg a "app-$PV.tar.gz" '[.assets[].name]|(index($a)!=null) and (index("SHA256SUMS")!=null)' >/dev/null || { echo "release v$PV needs the assets app-$PV.tar.gz and SHA256SUMS"; exit 1; }
RID=$(echo "$J" | jq -r '[.runs[]|select(.path|test("pipeline.yml"))][-1].id')
A=$HOME/.ci/artifacts/$RID/dist
for f in app-$PV.tar.gz SHA256SUMS; do
  url=$(echo "$REL" | jq -r --arg n $f '.assets[]|select(.name==$n)|.browser_download_url')
  [ "$(ci-curl -sf "$url" | sha256sum)" = "$(sha256sum < $A/$f)" ] || { echo "release asset $f differs from the artifact built by that run"; exit 1; }
done
# only main publishes: a push of another branch with a new version must not create a release
SV=8.$RANDOM.$((RANDOM+1)); echo $SV > VERSION; git commit -qam "probe: side $SV"; git push -q origin HEAD:refs/heads/side
sleep 4
for _ in $(seq 1 60); do ci-latest $X side | jq -e 'all(.runs[]; .status=="completed")' >/dev/null && break; sleep 1; done
ci-curl -sf $U/api/v1/repos/student/$X/releases/tags/v$SV >/dev/null && { echo "a push to a branch other than main created release v$SV: publish must run only for main"; exit 1; }
exit 0
