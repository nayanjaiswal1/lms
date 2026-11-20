D=/home/labuser/work/day-29/harden; F=$D/Dockerfile
[ -s "$F" ] || { echo "write /home/labuser/work/day-29/harden/Dockerfile"; exit 1; }
out=$(hadolint --no-color --failure-threshold warning "$F" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
read -r IMG DG < "$D/base-images.lock"
last=$(grep -iE '^[[:space:]]*FROM[[:space:]]' "$F" | tail -1 | awk '{for(i=2;i<=NF;i++) if ($i !~ /^--/) {print $i; exit}}')
[ "$last" = "$IMG@$DG" ] || { echo "the final FROM must be the approved base pinned by digest: FROM $IMG@$DG"; exit 1; }
grep -iE '^[[:space:]]*(ENV|ARG)[[:space:]].*(TOKEN|SECRET|PASSWORD|PASSWD|API_?KEY)' "$F" && { echo "never put secrets in ENV or ARG; they stay in the image history"; exit 1; }
grep -iE '^[[:space:]]*ADD[[:space:]]' "$F" && { echo "use COPY, ADD can fetch URLs and unpack archives"; exit 1; }
P=d29v$$; T=$(mktemp -d)
cleanup() { docker rm -f "$P" >/dev/null 2>&1; docker rmi -f "$P:t" "$P:ctx" >/dev/null 2>&1; rm -rf "$T"; }
trap cleanup EXIT
# 1) what the builder is sent: build a probe image from a copy of the folder with the student's .dockerignore
cp -a "$D" "$T/ctx"; printf 'FROM alpine:3.20\nCOPY . /ctx\n' > "$T/ctx/Dockerfile"
docker build -q -t "$P:ctx" "$T/ctx" >/dev/null 2>&1 || { echo "the probe build failed: keep the folder buildable"; exit 1; }
docker run --rm --entrypoint sh "$P:ctx" -c 'test ! -e /ctx/.env' || { echo ".env would be sent to the builder: add it to .dockerignore"; exit 1; }
# 2) the student's own Dockerfile, built for real
docker build -q -t "$P:t" "$D" >"$T/build.log" 2>&1 || { echo "docker build fails:"; tail -4 "$T/build.log"; exit 1; }
docker save -o "$T/img.tar" "$P:t"
python3 - "$T/img.tar" "$P:t" <<'PY' || exit 1
import json, re, subprocess, sys, tarfile
def fail(m): print(m); sys.exit(1)
ins = lambda r: json.loads(subprocess.run(["docker", "image", "inspect", r], capture_output=True, check=True).stdout)[0]
img = ins(sys.argv[2]); cfg = img["Config"]
u = (cfg.get("User") or "").split(":")[0]
if not u.isdigit() or int(u) < 1000: fail("finish with USER <numeric id of 1000 or more> so the container never runs as root (a numeric id also works with runAsNonRoot)")
hc = cfg.get("Healthcheck") or {}
if not hc.get("Test") or hc["Test"][0] == "NONE": fail("add a HEALTHCHECK")
cmd = (cfg.get("Entrypoint") or []) + (cfg.get("Cmd") or [])
if not cmd or cmd[0] in ("/bin/sh", "sh", "bash") : fail("keep CMD or ENTRYPOINT in exec form (JSON array) so the app is PID 1 and gets signals")
base = ins("python:3.12-alpine")["RootFS"]["Layers"]
if img["RootFS"]["Layers"][:len(base)] != base: fail("the image is not built on the approved base")
env = " ".join(cfg.get("Env") or [])
secrets = [l.split("=", 1)[1] for l in open("/home/labuser/work/day-29/harden/.env").read().split() if "=" in l]
hist = subprocess.run(["docker", "history", "--no-trunc", "--format", "{{.CreatedBy}}", sys.argv[2]], capture_output=True, text=True).stdout
if any(s in env or s in hist for s in secrets): fail("a secret value is baked into the image environment or history")
t = tarfile.open(sys.argv[1])
for l in json.load(t.extractfile("manifest.json"))[0]["Layers"]:
    for n in tarfile.open(fileobj=t.extractfile(l)).getnames():
        if re.search(r"(^|/)\.env$", n): fail("a .env file is inside an image layer (%s): keep it out of the build" % n)
PY
# 3) run it
docker run -d --name "$P" --health-interval 1s --health-timeout 2s --health-retries 3 -p 18029:8080 "$P:t" >/dev/null || { echo "the container does not start"; exit 1; }
ok=
for i in $(seq 1 20); do
  [ "$(docker inspect -f '{{.State.Health.Status}}' "$P")" = healthy ] && ok=1 && break
  [ "$(docker inspect -f '{{.State.Running}}' "$P")" = true ] || break
  sleep 0.5
done
[ -n "$ok" ] || { echo "the container never became healthy (docker inspect shows the probe output): the HEALTHCHECK must succeed against the running app"; exit 1; }
body=$(curl -s -m 3 localhost:18029) || { echo "nothing answers on port 8080 inside the container"; exit 1; }
uid=${body#uid=}
[ "$uid" -ge 1000 ] 2>/dev/null || { echo "the app must run as an unprivileged user (it reported: $body)"; exit 1; }
