T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
ln -s /opt/trivy-cache/db "$T/db"
trv() { trivy --cache-dir "$T" "$@"; }
D=/home/labuser/work/day-86
trv fs --scanners vuln --severity HIGH,CRITICAL --ignore-unfixed --skip-db-update --quiet --format json -o "$D/scan.json" "$D/.orig/app"
