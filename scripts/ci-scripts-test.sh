#!/usr/bin/env bash
# scripts/ci-scripts-test.sh — behaviour tests of the CI scripts that decide what gets skipped or pushed, run by CI's
# deploy-config job. Needs only git, curl and python3: GitHub is a local stub (GITHUB_API) and docker is a fake.
set -euo pipefail
scripts="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
tmp="$(mktemp -d)"
server=""
trap '[[ -z "$server" ]] || kill "$server" 2>/dev/null || true; rm -rf "$tmp"' EXIT

fail=0
expect() { # <name> <wanted line> <output>
  if grep -qxF -- "$2" <<<"$3"; then echo "ok: $1"; else echo "FAIL: $1: want '$2', got: $3" >&2; fail=1; fi
}

# A repo with a green commit, then a backend change, then a docs-only change.
repo="$tmp/repo"
mkdir -p "$repo/lab-images" "$tmp/api" "$tmp/jenkins" "$tmp/bin"
cd "$repo"
git init -q .
git config user.name test
git config user.email test@example.invalid
git remote add origin https://github.com/o/r.git
commit() {
  mkdir -p "$(dirname "$1")"
  echo "$2" >>"$1"
  git add -A
  git commit -qm "$2"
  git rev-parse HEAD
}
green="$(commit lab-images/Dockerfile base)"
changed="$(commit content/bundles/x/a.md content)"
head="$(commit docs/a.md docs)"
echo "$green" >"$tmp/jenkins/mindforge-last-green-sha"

# ── ci-gh-handshake.sh against a stub GitHub API ─────────────────────────────
cat >"$tmp/stub.py" <<'PY'
import http.server, os, sys
root = sys.argv[1]
class H(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_GET(self):
        path = os.path.join(root, self.path.split('?')[0].split('/')[-2])
        body = open(path, 'rb').read() if os.path.exists(path) else b'{"check_runs": []}'
        self.send_response(200)
        self.end_headers()
        self.wfile.write(body)
s = http.server.HTTPServer(('127.0.0.1', 0), H)
print(s.server_port, flush=True)
s.serve_forever()
PY
python3 "$tmp/stub.py" "$tmp/api" >"$tmp/port" &
server=$!
for _ in $(seq 50); do [[ -s "$tmp/port" ]] && break; sleep 0.1; done
port="$(cat "$tmp/port")"

# checks <sha> <name:conclusion[:app]>...
checks() {
  local sha="$1" i=0 sep="" c name conclusion app
  shift
  {
    printf '{"check_runs":['
    for c in "$@"; do
      IFS=: read -r name conclusion app <<<"$c"
      i=$((i + 1))
      printf '%s{"id":%d,"name":"%s","status":"completed","conclusion":"%s","app":{"slug":"%s"}}' \
        "$sep" "$i" "$name" "$conclusion" "${app:-github-actions}"
      sep=","
    done
    printf ']}'
  } >"$tmp/api/$sha"
}
handshake() {
  GITHUB_TOKEN=t GITHUB_API="http://127.0.0.1:$port" JENKINS_HOME="$tmp/jenkins" GIT_COMMIT="$head" GH_CI_WAIT_SECS=0 \
    bash "$scripts/ci-gh-handshake.sh" 2>/dev/null
}
checks "$head" ci-ok:success backend:skipped
checks "$changed" backend:success
expect "handshake: every change since green has its job" proven=true "$(handshake)"
checks "$changed" backend:skipped
expect "handshake: a skipped job on an earlier commit proves nothing" proven=false "$(handshake)"
checks "$changed" backend:success:some-other-app
expect "handshake: another app's check does not count" proven=false "$(handshake)"
checks "$changed" backend:success
checks "$head" ci-ok:failure
expect "handshake: a failed ci-ok on HEAD" proven=false "$(handshake)"
checks "$head" ci-ok:success
rm "$tmp/jenkins/mindforge-last-green-sha"
expect "handshake: no recorded green sha" proven=false "$(handshake)"
echo "$green" >"$tmp/jenkins/mindforge-last-green-sha"

# Backend tests read files outside backend/ (scripts/backend-test-inputs.re): a change there needs the backend job too.
base="$head"
for input in docs/ai-connector.md frontend/lib/paths/skill-template.ts scripts/lib-lab-images.sh; do
  git reset -q --hard "$base"
  outside="$(commit "$input" outside)"
  head="$(commit docs/b.md later)"
  checks "$changed" backend:success
  checks "$head" ci-ok:success
  checks "$outside" backend:skipped frontend:success
  expect "handshake: $input without a backend job" proven=false "$(handshake)"
  checks "$outside" backend:success frontend:success
  expect "handshake: $input with its backend job" proven=true "$(handshake)"
  echo "$head" >"$tmp/jenkins/mindforge-last-green-sha"
  git reset -q --hard "$base"
  echo "$base" >"$tmp/jenkins/mindforge-last-green-sha"
  commit "$input" outside >/dev/null
  expect "ci-changed: $input runs the backend tests" backend=true "$(JENKINS_HOME="$tmp/jenkins" bash "$scripts/ci-changed.sh")"
  echo "$green" >"$tmp/jenkins/mindforge-last-green-sha"
done

# a code-only change publishes no content and leaves monitoring alone; a fixture change publishes
git rev-parse HEAD >"$tmp/jenkins/mindforge-last-green-sha"
commit backend/internal/x/x.go code >/dev/null
got="$(JENKINS_HOME="$tmp/jenkins" bash "$scripts/ci-changed.sh")"
expect "ci-changed: code only skips content" content=false "$got"
expect "ci-changed: code only skips monitoring" monitoring=false "$got"
commit backend/db/fixtures/platform-author.sql fixture >/dev/null
expect "ci-changed: a fixture publishes content" content=true "$(JENKINS_HOME="$tmp/jenkins" bash "$scripts/ci-changed.sh")"
echo "$green" >"$tmp/jenkins/mindforge-last-green-sha"

# ── lab images: a fake docker (local image store + registry in files) and the real lib with its own image list ──
export FAKE="$tmp/fake" FAKE_LOG="$tmp/docker.log"
cat >"$tmp/bin/docker" <<'SH'
#!/usr/bin/env bash
echo "$*" >>"$FAKE_LOG"
key() { local k="${1//\//_}"; echo "${k//:/_}"; }
resolve() { if [[ "$1" == sha256:* ]]; then echo "$1"; else cat "$FAKE/tags/$(key "$1")" 2>/dev/null; fi; }
have() { [[ -n "$1" && -f "$FAKE/local/$(key "$1")" ]]; }
case "$1" in
  tag)
    id="$(resolve "$2")"
    have "$id" || exit 1
    echo "$id" >"$FAKE/tags/$(key "$3")"
    ;;
  image)
    ref="${*: -1}"
    id="$(resolve "$ref")"
    have "$id" || exit 1
    [[ "$*" != *RootFS* ]] || echo "[\"layer-$id\"]"
    ;;
  build)
    n="$(($(cat "$FAKE/count" 2>/dev/null || echo 0) + 1))"
    echo "$n" >"$FAKE/count"
    while [[ $# -gt 0 && "$1" != -t ]]; do shift; done
    touch "$FAKE/local/$(key "sha256:built$n")"
    echo "sha256:built$n" >"$FAKE/tags/$(key "$2")"
    echo "sha256:built$n"
    ;;
  push) [[ -n "${FAKE_PUSH_LOST:-}" ]] || cp "$FAKE/tags/$(key "$2")" "$FAKE/registry/$(key "$2")" ;;
  pull)
    id="$(cat "$FAKE/registry/$(key "${*: -1}")")" || exit 1
    touch "$FAKE/local/$(key "$id")"
    echo "$id" >"$FAKE/tags/$(key "${*: -1}")"
    ;;
  manifest)
    if [[ -n "${FAKE_REGISTRY_DOWN:-}" ]]; then echo "failed to configure transport: error pinging v2 registry" >&2; exit 1; fi
    id="$(cat "$FAKE/registry/$(key "${*: -1}")" 2>/dev/null)" || { echo "no such manifest: ${*: -1}" >&2; exit 1; }
    printf '{"config":{"digest":"%s"}}\n' "$id"
    ;;
esac
SH
chmod +x "$tmp/bin/docker"
PATH="$tmp/bin:$PATH"

repo="$tmp/project"
mkdir -p "$repo/scripts"
cd "$repo"
git init -q .
git config user.name test
git config user.email test@example.invalid
cp "$scripts/push-lab-images.sh" "$scripts/ci-lab-runtime.sh" "$scripts/lib-lab-images.sh" scripts/
python3 - scripts/lib-lab-images.sh <<'PY'
import re, sys
path = sys.argv[1]
specs = ''.join('  "lab-images/%s/Dockerfile|mindforge/%s:1|lab-images/%s"\n' % (d, n, d)
                for d, n in (('v', 'verified'), ('u', 'unlisted'), ('d', 'lab-debug')))
text, found = re.subn(r'LAB_IMAGE_SPECS=\(\n.*?\n\)', lambda m: 'LAB_IMAGE_SPECS=(\n' + specs + ')', open(path).read(), flags=re.S)
assert found == 1
open(path, 'w').write(text)
PY
# stands in for the artifact assembly: "complete" when the cache holds the marker for that image
cat >scripts/import-lab-artifacts.sh <<'SH'
for cache; do [[ "$cache" == --assemble-only ]] && break; last="$cache"; done
[[ -f "$last/complete-$LAB_IMAGE" ]]
SH
write() {
  mkdir -p "$(dirname "$1")"
  printf '%s\n' "$2" >"$1"
}
write lab-images/v/Dockerfile 'FROM base'
write lab-images/u/Dockerfile $'FROM base AS build\nCOPY --from=build /out /out\nCOPY --chown=1:1 tool.sh /usr/bin/'
write lab-images/u/tool.sh v1
write lab-images/d/Dockerfile 'FROM base'
write content/bundles/x/a.md a
git add -A && git commit -qm base

export REGISTRY=registry.test LAB_IMAGE_STATE_DIR="$tmp/image-state"
record="$tmp/record"
key() { local k="${1//\//_}"; echo "${k//:/_}"; }
reset_docker() {
  rm -rf "$FAKE" "$LAB_IMAGE_STATE_DIR"
  mkdir -p "$FAKE/local" "$FAKE/tags" "$FAKE/registry"
  : >"$FAKE_LOG"
}
serve() { echo "$2" >"$FAKE/registry/$(key "registry.test/$1")"; }
served() { cat "$FAKE/registry/$(key "registry.test/$1")" 2>/dev/null || true; }
local_image() { touch "$FAKE/local/$(key "$1")"; }
is() { if [[ "$2" == "$3" ]]; then echo "ok: $1"; else echo "FAIL: $1: want '$2', got '$3'" >&2; fail=1; fi; }
push() { if bash scripts/push-lab-images.sh "$@" >"$tmp/push.log" 2>&1; then echo pushed; else echo refused; fi; }
vpush() { VERIFIED_IMAGES_FILE="$record" push; }
resolve_id() { bash -c 'set -euo pipefail; . scripts/lib-lab-images.sh; lab_image_resolve "$1"' _ "$1" 2>/dev/null; }
record_of() { # <name> <id>...
  {
    bash -c '. scripts/lib-lab-images.sh; lab_record_header'
    printf '%s %s\n' "$@"
  } >"$record"
}
builds() { grep -c '^build ' "$FAKE_LOG" || true; }

# resolve: one image per set of inputs
reset_docker
first="$(resolve_id mindforge/unlisted:1)"
is "resolve: unchanged inputs reuse the build" "$first 1" "$(resolve_id mindforge/unlisted:1) $(builds)"
write lab-images/u/unrelated x
is "resolve: a context file the image does not copy changes nothing" "$first" "$(resolve_id mindforge/unlisted:1)"
write lab-images/u/tool.sh v2
if [[ "$(resolve_id mindforge/unlisted:1)" != "$first" ]]; then echo "ok: resolve: a changed COPY source builds"; else
  echo "FAIL: resolve: a changed COPY source was not rebuilt" >&2
  fail=1
fi
git checkout -q lab-images/u/tool.sh && rm lab-images/u/unrelated

# without a record nothing overwrites the default (production) registry
reset_docker
for default in "" localhost:5000 127.0.0.1:5000; do
  is "push: no record, registry '${default:-default}' is refused" "refused 0" "$(REGISTRY="$default" push) $(grep -c '^push ' "$FAKE_LOG" || true)"
done
serve mindforge/verified:1 sha256:live
is "bootstrap: succeeds" pushed "$(push --bootstrap)"
is "bootstrap: never overwrites a served tag" sha256:live "$(served mindforge/verified:1)"
if [[ -n "$(served mindforge/unlisted:1)" && -n "$(served mindforge/lab-debug:1)" ]]; then echo "ok: bootstrap: pushes the missing tags"; else
  echo "FAIL: bootstrap left a tag missing" >&2
  fail=1
fi
reset_docker
is "bootstrap: an unreadable registry is not an empty one" "refused 0" "$(FAKE_REGISTRY_DOWN=1 push --bootstrap) $(grep -c '^push ' "$FAKE_LOG" || true)"

# verified mode
reset_docker
local_image sha256:good
local_image sha256:debug
record_of mindforge/verified:1 sha256:good mindforge/lab-debug:1 sha256:debug
serve mindforge/unlisted:1 sha256:old
is "push: verified ids are pushed" pushed "$(vpush)"
is "push: the registry serves the recorded id" sha256:good "$(served mindforge/verified:1)"
is "push: a recorded image is never built" 0 "$(builds)"
is "unlisted: a tag served before tracking is kept" sha256:old "$(served mindforge/unlisted:1)"
is "unlisted: unchanged inputs keep it" "pushed sha256:old 0" "$(vpush) $(served mindforge/unlisted:1) $(builds)"
write lab-images/u/unrelated x
git add -A && git commit -qm unrelated
record_of mindforge/verified:1 sha256:good mindforge/lab-debug:1 sha256:debug
is "unlisted: an unrelated context file keeps it" "pushed sha256:old 0" "$(vpush) $(served mindforge/unlisted:1) $(builds)"
write lab-images/u/tool.sh v2
git commit -qam tool
record_of mindforge/verified:1 sha256:good mindforge/lab-debug:1 sha256:debug
is "unlisted: changed inputs rebuild and push it" "pushed sha256:built1" "$(vpush) $(served mindforge/unlisted:1)"

rm "$FAKE/local/$(key sha256:good)"
is "push: pruned local image is fine while the registry serves the id" pushed "$(vpush)"
rm "$FAKE/local/$(key sha256:good)" # the pull above restored it
serve mindforge/verified:1 sha256:other
is "push: pruned local image the registry lacks is refused" refused "$(vpush)"
local_image sha256:good
is "push: a registry that serves another id after the push is refused" refused "$(FAKE_PUSH_LOST=1 vpush)"
write content/bundles/x/a.md b
git commit -qam content
is "push: a record of other bundle content is refused" refused "$(vpush)"
git revert --no-edit HEAD >/dev/null
record_of mindforge/verified:1 sha256:good
write lab-images/v/Dockerfile 'FROM other'
git commit -qam image
is "push: a record of another lab-images tree is refused" refused "$(vpush)"
is "push: a record plus a flag is refused" refused "$(VERIFIED_IMAGES_FILE="$record" push --unverified)"

# ── ci-lab-runtime.sh: when the verify stages must run, and what 'Check labs' may rely on ──
reset_docker
runtime() { VERIFIED_IMAGES_FILE="$record" LAB_VERIFY_CACHE="$tmp/lab-cache" bash scripts/ci-lab-runtime.sh "$@" 2>/dev/null; }
rm -f "$record"
out="$(runtime)"
expect "lab runtime: no record forces bundle verify" bundles_stale=true "$out"
expect "lab runtime: an incomplete cache forces lab verify" labs_missing=true "$out"
debug="$(resolve_id mindforge/lab-debug:1)"
verified="$(resolve_id mindforge/verified:1)"
touch "$tmp/lab-cache/complete-$debug"
record_of mindforge/verified:1 "$verified" mindforge/lab-debug:1 "$debug"
out="$(runtime)"
expect "lab runtime: a current record needs no bundle verify" bundles_stale=false "$out"
expect "lab runtime: a complete cache needs no lab verify" labs_missing=false "$out"
is "lab runtime: recorded prints the lab-debug id" "$debug" "$(runtime recorded)"
record_of mindforge/verified:1 sha256:older mindforge/lab-debug:1 "$debug"
expect "lab runtime: a recorded id that is not the current build forces bundle verify" bundles_stale=true "$(runtime)"
is "lab runtime: recorded refuses an image nothing can push" refused "$(runtime recorded >/dev/null && echo accepted || echo refused)"
echo "# lab-images 0000 content 0000" >"$record"
is "lab runtime: recorded refuses a stale record" refused "$(runtime recorded >/dev/null && echo accepted || echo refused)"

# ── import-lab-artifacts.sh: a probe or gate (assemble-only) must not prune the served image's cache entries ──
mkdir -p "$tmp/importer/scripts" "$tmp/importer/backend" "$tmp/cache"
cp "$scripts/import-lab-artifacts.sh" "$tmp/importer/scripts/"
echo 'echo 0123456789abcdef' >"$tmp/importer/scripts/checker-id.sh"
printf '#!/usr/bin/env bash\necho "$*" >>"$FAKE_LOG"\n' >"$tmp/bin/go"
printf '#!/usr/bin/env bash\necho runtime-id\n' >"$tmp/bin/docker"
chmod +x "$tmp/bin/go"
assemble() { # <extra args>...: the coursegen command line of an assembly
  : >"$FAKE_LOG"
  LAB_IMAGE=img bash "$tmp/importer/scripts/import-lab-artifacts.sh" --target local --from-cache "$tmp/cache" "$@" "$tmp/labset" >/dev/null 2>&1 || true
  cat "$FAKE_LOG"
}
gate="$(assemble --assemble-only)"
is "import: assemble-only never prunes" "1 0" "$(grep -c -- --cached-only <<<"$gate") $(grep -c -- --prune <<<"$gate" || true)"
is "import: a real import prunes" 1 "$(assemble | grep -c -- --prune || true)"

# ── content-release.sh: opt-in, only on a healthy matching rollout, once per release + content head ──
mkdir -p "$tmp/cr/scripts" "$tmp/crbin" "$tmp/crstate"
cp "$scripts/content-release.sh" "$tmp/cr/scripts/"
printf '#!/usr/bin/env bash\ncase "$1" in describe) echo v1.0.0;; ls-remote) printf "%%s\\trefs/heads/master\\n" "$CR_HEAD";; esac\n' >"$tmp/crbin/git"
printf '#!/usr/bin/env bash\necho "{\\"data\\":{\\"version\\":\\"$CR_RUNNING\\"}}"\n' >"$tmp/crbin/curl"
printf '#!/usr/bin/env bash\necho "$1:${DRY_RUN:-0}" >>"$CR_LOG"\n' >"$tmp/crbin/hook"
chmod +x "$tmp/crbin/hook" "$tmp/crbin/git" "$tmp/crbin/curl"
echo key >"$tmp/cr.key"
crun() { # <running version> <content head>: the steps that ran (sync, dry run, publish, drift)
  : >"$tmp/cr.log"
  PATH="$tmp/crbin:$PATH" CR_LOG="$tmp/cr.log" CR_RUNNING="$1" CR_HEAD="$2" STATE_DIR="$tmp/crstate" LMS_CONTENT_KEY_FILE="$tmp/cr.key" KUBECTL=true \
    SYNC_CMD="$tmp/crbin/hook sync" PUBLISH_CMD="$tmp/crbin/hook publish" DRIFT_CMD="$tmp/crbin/hook drift" \
    bash "$tmp/cr/scripts/content-release.sh" >/dev/null 2>&1 || echo failed >>"$tmp/cr.log"
  tr '\n' ' ' <"$tmp/cr.log"
}
is "content-release: off until enabled" "" "$(crun v1.0.0 aaa)"
touch "$tmp/crstate/content-publish.enabled"
is "content-release: a release that is not running yet is skipped" "" "$(crun v0.9.0 aaa)"
is "content-release: rehearsal, then publish, then drift" "sync:0 publish:1 publish:0 drift:0 " "$(crun v1.0.0 aaa)"
is "content-release: already published is a no-op" "" "$(crun v1.0.0 aaa)"
is "content-release: new content head publishes again" "sync:0 publish:1 publish:0 drift:0 " "$(crun v1.0.0 bbb)"

# ── cpu-per-request.sh: cgroup lookup for both drivers, per-request arithmetic, failed requests ──
mkdir -p "$tmp/cpubin" "$tmp/cg/kubepods.slice/kubepods-podaa_1.slice" "$tmp/cg/kubepods/podbb-2"
cat >"$tmp/cpubin/kubectl" <<'SH'
#!/usr/bin/env bash
case "$*" in *"get svc"*) echo 10.0.0.1 ;; *"-n mindforge get pods"*) printf 'backend-x aa-1\npostgres-0 bb-2\n' ;; esac
SH
cat >"$tmp/cpubin/curl" <<'SH'
#!/usr/bin/env bash
for d in kubepods.slice/kubepods-podaa_1.slice:20000 kubepods/podbb-2:5000; do
  f="$CGROUP_ROOT/${d%:*}/cpu.stat"
  echo "usage_usec $(($(awk '{print $2}' "$f") + ${d#*:}))" >"$f.new" && mv "$f.new" "$f"
done
for _ in $(seq "$REQUESTS"); do echo "$FAKE_CODE"; done
SH
cat >"$tmp/cpubin/perf" <<'SH'
#!/usr/bin/env bash
while [[ "$1" != -o ]]; do shift; done
printf '4000000,,instructions,kubepods/podbb-2,1,100.00,,\n2000000,,cycles,kubepods/podbb-2,1,100.00,,\n' >"$2"
shift 3
"$@"
SH
chmod +x "$tmp/cpubin/"*
echo "usage_usec 100" >"$tmp/cg/kubepods.slice/kubepods-podaa_1.slice/cpu.stat"
echo "usage_usec 100" >"$tmp/cg/kubepods/podbb-2/cpu.stat"
cpurun() { PATH="$tmp/cpubin:$PATH" CGROUP_ROOT="$tmp/cg" NAMESPACES=mindforge REQUESTS=10 PAUSE=0 FAKE_CODE="$1" bash "$scripts/cpu-per-request.sh" 2>&1 && echo "exit 0" || echo "exit 1"; }
out="$(cpurun 200)"
expect "cpu-per-request: systemd cgroup, no counters" "| mindforge/backend-x | 2.00 | n/a | n/a | n/a |" "$out"
expect "cpu-per-request: cgroupfs cgroup with counters" "| mindforge/postgres-0 | 0.50 | 400000 | 200000 | 2.00 |" "$out"
expect "cpu-per-request: endpoint heading" "## frontend /healthz" "$out"
expect "cpu-per-request: all requests answered" "exit 0" "$out"
expect "cpu-per-request: refused requests fail the run" "exit 1" "$(cpurun 429)"

exit "$fail"
