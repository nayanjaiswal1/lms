D=/home/labuser/work/day-98; A=$D/app
[ -f "$A/Makefile" ] || { echo "no Makefile in $A"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fresh() { rm -rf "$T/w"; mkdir -p "$T/w"; cp "$D/.orig/main.py" "$D/.orig/test_app.py" "$D/.orig/VERSION" "$A/Makefile" "$T/w/"; }
mk() { (cd "$T/w" && make "$@" >/dev/null 2>&1); }
rep() { cat "$T/w/ci-report.txt" 2>/dev/null | tr '\n' '|'; }
fresh; mk ci || { echo "make ci must pass on the clean project"; exit 1; }
[ "$(rep)" = "lint ok|test ok|build ok|" ] || { echo "ci-report.txt for a clean run must be: lint ok / test ok / build ok (one per line), got: $(rep)"; exit 1; }
[ -s "$T/w/dist/app-1.0.0.tar.gz" ] || { echo "a passing ci must leave dist/app-1.0.0.tar.gz"; exit 1; }
fresh; printf 'def broken(:\n' >> "$T/w/main.py"; mkdir -p "$T/w/dist"; echo stale > "$T/w/dist/stale.tar.gz"
mk ci && { echo "make ci must fail when lint fails"; exit 1; }
[ "$(rep)" = "lint FAILED|test skipped|build skipped|" ] || { echo "after a lint failure ci-report.txt must be: lint FAILED / test skipped / build skipped, got: $(rep)"; exit 1; }
[ ! -e "$T/w/dist" ] || { echo "a failed ci must leave no dist/ (start every run clean, never ship an old artifact)"; exit 1; }
fresh; sed -i 's/UNIT_PRICE = 5/UNIT_PRICE = 6/' "$T/w/main.py"
mk ci && { echo "make ci must fail when a test fails"; exit 1; }
[ "$(rep)" = "lint ok|test FAILED|build skipped|" ] || { echo "after a test failure ci-report.txt must be: lint ok / test FAILED / build skipped, got: $(rep)"; exit 1; }
[ ! -e "$T/w/dist" ] || { echo "a failed ci must not build an artifact"; exit 1; }
exit 0
