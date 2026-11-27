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

# ── ci-changed.sh: a missing or stale verified-images record forces 'Bundle verify' ──
echo "$changed" >"$tmp/jenkins/mindforge-last-green-sha" # only docs changed since
record="$tmp/jenkins/mindforge-verified-lab-images"
changed_out() { JENKINS_HOME="$tmp/jenkins" VERIFIED_IMAGES_FILE="$record" bash "$scripts/ci-changed.sh"; }
expect "ci-changed: no record forces bundle verify" bundles=true "$(changed_out)"
echo "# lab-images $(git rev-parse HEAD:lab-images)" >"$record"
expect "ci-changed: current record, nothing relevant changed" bundles=false "$(changed_out)"
echo "# lab-images 0000" >"$record"
expect "ci-changed: stale record forces bundle verify" bundles=true "$(changed_out)"

# ── push-lab-images.sh: pushes the verified id, never rebuilds it, and refuses a registry that serves another ──
cat >"$tmp/bin/docker" <<'SH'
#!/usr/bin/env bash
echo "$*" >>"$FAKE_LOG"
case "$1" in
  manifest) printf '{"config":{"digest":"%s"}}\n' "$FAKE_SERVED" ;;
  image) [[ -n "$FAKE_LOCAL" ]] ;;
esac
SH
chmod +x "$tmp/bin/docker"
mkdir -p "$tmp/project/scripts"
cp "$scripts/push-lab-images.sh" "$tmp/project/scripts/"
echo 'LAB_IMAGE_SPECS=("df|mindforge/verified:1|." "df2|mindforge/unverified:1|.")' >"$tmp/project/scripts/lib-lab-images.sh"
cp -r "$repo/.git" "$tmp/project/.git"
printf '# lab-images %s\nmindforge/verified:1 sha256:good\n' "$(git rev-parse HEAD:lab-images)" >"$record"
push() { # <served id> <local image present?>
  : >"$tmp/docker.log"
  if FAKE_LOG="$tmp/docker.log" FAKE_SERVED="$1" FAKE_LOCAL="$2" PATH="$tmp/bin:$PATH" REGISTRY=registry.test \
    VERIFIED_IMAGES_FILE="$record" bash "$tmp/project/scripts/push-lab-images.sh" >/dev/null 2>&1; then echo pushed; else echo refused; fi
}
expect "push: verified id is tagged and pushed" pushed "$(push sha256:good 1)"
expect "push: it tags the recorded id" "tag sha256:good registry.test/mindforge/verified:1" "$(cat "$tmp/docker.log")"
if grep -q '^build .*verified:1' <(grep -v unverified "$tmp/docker.log"); then
  echo "FAIL: push rebuilt a verified image" >&2
  fail=1
fi
expect "push: registry serving another id is refused" refused "$(push sha256:other 1)"
expect "push: pruned local image is fine while the registry serves the id" pushed "$(push sha256:good '')"
expect "push: pruned local image the registry lacks is refused" refused "$(push sha256:other '')"
echo "# lab-images 0000" >"$record"
expect "push: record of another lab-images tree is refused" refused "$(push sha256:good 1)"

exit "$fail"
