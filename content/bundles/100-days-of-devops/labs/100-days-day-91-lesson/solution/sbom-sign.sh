T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
ln -s /opt/trivy-cache/db "$T/db"
trv() { trivy --cache-dir "$T" "$@"; }
D=/home/labuser/work/day-91
cd "$D"
[ -f keys/cosign.key ] || { cd keys; COSIGN_PASSWORD="" cosign generate-key-pair >/dev/null 2>&1; cd "$D"; }
trv fs --scanners vuln --format cyclonedx --skip-db-update --quiet -o "$D/sbom.cdx.json" "$D/app" 2>/dev/null
n=$(trv sbom --severity HIGH,CRITICAL --skip-db-update --quiet --format json "$D/sbom.cdx.json" 2>/dev/null | python3 -c "import sys,json;print(sum(len(r.get('Vulnerabilities') or []) for r in json.load(sys.stdin).get('Results') or []))")
echo "$n" > "$D/sbom-findings.txt"
COSIGN_PASSWORD="" cosign sign-blob --key "$D/keys/cosign.key" --tlog-upload=false --output-signature "$D/sbom.cdx.json.sig" "$D/sbom.cdx.json" >/dev/null 2>&1