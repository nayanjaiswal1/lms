D=/home/labuser/work/day-98; A=$D/app
[ -f "$A/Makefile" ] || { echo "no Makefile in $A"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fresh() { rm -rf "$T/w"; mkdir -p "$T/w"; cp "$D/.orig/main.py" "$D/.orig/test_app.py" "$D/.orig/VERSION" "$A/Makefile" "$T/w/"; }
mk() { (cd "$T/w" && make "$@" >/dev/null 2>&1); }
fresh; mk lint || { echo "make lint must pass on the clean project"; exit 1; }
mk test || { echo "make test must pass on the clean project"; exit 1; }
fresh; printf 'def broken(:\n' >> "$T/w/main.py"
mk lint && { echo "make lint must fail (non-zero) when a file has a syntax error"; exit 1; }
fresh; printf '#\tx\n' >> "$T/w/main.py"
mk lint && { echo "make lint must fail when a .py file contains a tab character"; exit 1; }
fresh; sed -i 's/UNIT_PRICE = 5/UNIT_PRICE = 6/' "$T/w/main.py"
mk lint || { echo "make lint must still pass when only behaviour changed"; exit 1; }
mk test && { echo "make test must fail when the behaviour changed (does it really run the unit tests?)"; exit 1; }
exit 0
