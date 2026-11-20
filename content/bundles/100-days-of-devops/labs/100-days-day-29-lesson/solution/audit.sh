D=/home/labuser/work/day-29
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
docker save -o "$T/img.tar" app:1.0
python3 - "$D/audit.txt" "$T/img.tar" <<'PY'
import json, re, subprocess, sys, tarfile
cfg = json.loads(subprocess.run(["docker", "image", "inspect", "app:1.0"], capture_output=True, check=True).stdout)[0]["Config"]
out = []
if cfg.get("User", "") in ("", "0", "root"): out.append("user=root")
out += ["secret-env=" + e.split("=", 1)[0] for e in cfg.get("Env") or [] if re.search(r"TOKEN|SECRET|PASSWORD|PASSWD|API_?KEY", e.split("=", 1)[0])]
t = tarfile.open(sys.argv[2])
for l in json.load(t.extractfile("manifest.json"))[0]["Layers"]:
    out += ["secret-file=" + re.sub(r"^\./", "", n) for n in tarfile.open(fileobj=t.extractfile(l)).getnames() if re.search(r"(^|/)(\.env|id_rsa|[^/]*\.pem|[^/]*\.key)$", n)]
open(sys.argv[1], "w").write("\n".join(out) + "\n")
PY
