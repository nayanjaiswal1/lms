D=/home/labuser/work/day-29
[ -s "$D/audit.txt" ] || { echo "write your findings to /home/labuser/work/day-29/audit.txt"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
docker save -o "$T/img.tar" app:1.0 || { echo "image app:1.0 is missing: run the lab setup again"; exit 1; }
python3 - "$D/audit.txt" "$T/img.tar" <<'PY'
import json, re, subprocess, sys, tarfile
cfg = json.loads(subprocess.run(["docker", "image", "inspect", "app:1.0"], capture_output=True, check=True).stdout)[0]["Config"]
want = set()
if cfg.get("User", "") in ("", "0", "root"): want.add("user=root")
for e in cfg.get("Env") or []:
    k = e.split("=", 1)[0]
    if re.search(r"TOKEN|SECRET|PASSWORD|PASSWD|API_?KEY", k, re.I): want.add("secret-env=" + k)
t = tarfile.open(sys.argv[2])
for l in json.load(t.extractfile("manifest.json"))[0]["Layers"]:
    for n in tarfile.open(fileobj=t.extractfile(l)).getnames():
        n = re.sub(r"^\./", "", n)
        if re.search(r"(^|/)(\.env|id_rsa|[^/]*\.pem|[^/]*\.key)$", n): want.add("secret-file=" + n)
got = {re.sub(r"\s+", "", l) for l in open(sys.argv[1]).read().splitlines() if l.strip()}
if got - want: print("not a finding in this image (check each line against the config and layers): " + ", ".join(sorted(got - want))); sys.exit(1)
if want - got: print("%d finding(s) missing: look at the user, the environment variables and the files inside the layers" % len(want - got)); sys.exit(1)
PY
