T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
ln -s /opt/trivy-cache/db "$T/db"
trv() { trivy --cache-dir "$T" "$@"; }
D=/home/labuser/work/day-91
PUB="$D/keys/cosign.pub"; S="$D/sbom.cdx.json"
[ -s "$S" ] || { echo "sbom.cdx.json not found"; exit 1; }
[ -s "$S.sig" ] || { echo "sbom.cdx.json.sig not found: sign the SBOM"; exit 1; }
cosign verify-blob --key "$PUB" --signature "$S.sig" --insecure-ignore-tlog "$S" >/dev/null 2>&1 || { echo "the SBOM signature does not verify against keys/cosign.pub (sign after you generate the SBOM, with your key)"; exit 1; }
cd "$T"
trv fs --scanners vuln --format cyclonedx --skip-db-update --quiet -o "$T/ref.json" "$D/app" 2>/dev/null
trv sbom --severity HIGH,CRITICAL --skip-db-update --quiet --format json -o "$T/refsbom.json" "$S" 2>/dev/null
python3 - "$S" "$T/ref.json" "$T/refsbom.json" "$D/sbom-findings.txt" <<'PY'
import sys, json
try:
    mine = json.load(open(sys.argv[1]))
except Exception:
    print("sbom.cdx.json is not valid JSON"); sys.exit(1)
if mine.get("bomFormat") != "CycloneDX":
    print("the SBOM must be CycloneDX (--format cyclonedx)"); sys.exit(1)
ref = json.load(open(sys.argv[2]))
names = lambda d: sorted((c.get("name"), c.get("version")) for c in d.get("components", []) if c.get("type") == "library")
if names(mine) != names(ref):
    print("the SBOM does not list the libraries of app/ (%d found, %d expected): generate it from the app directory" % (len(names(mine)), len(names(ref)))); sys.exit(1)
sc = json.load(open(sys.argv[3]))
n = sum(len(r.get("Vulnerabilities") or []) for r in sc.get("Results") or [])
try:
    got = int(open(sys.argv[4]).read().strip())
except Exception:
    print("write the number of HIGH and CRITICAL findings from scanning the SBOM into sbom-findings.txt"); sys.exit(1)
if got != n:
    print("sbom-findings.txt says %d, scanning the SBOM with trivy sbom shows %d HIGH/CRITICAL" % (got, n)); sys.exit(1)
PY
