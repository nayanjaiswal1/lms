D=/home/labuser/work/day-98; A=$D/app
[ -f "$A/Makefile" ] || { echo "no Makefile in $A"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fresh() { rm -rf "$T/w"; mkdir -p "$T/w"; cp "$D/.orig/main.py" "$D/.orig/test_app.py" "$D/.orig/VERSION" "$A/Makefile" "$T/w/"; }
mk() { (cd "$T/w" && make "$@" >/dev/null 2>&1); }
fresh; echo 3.4.5 > "$T/w/VERSION"
mk build || { echo "make build failed"; exit 1; }
f="$T/w/dist/app-3.4.5.tar.gz"
[ -s "$f" ] && [ -s "$T/w/dist/app-3.4.5.sha256" ] || { echo "make build must write dist/app-<VERSION>.tar.gz and dist/app-<VERSION>.sha256 (VERSION is read from the VERSION file)"; exit 1; }
(cd "$T/w/dist" && sha256sum -c --status app-3.4.5.sha256) || { echo "dist/app-3.4.5.sha256 does not verify with: cd dist && sha256sum -c app-3.4.5.sha256"; exit 1; }
list=$(tar -tzf "$f" | sed 's#^\./##' | sort | tr '\n' ' ')
[ "$list" = "VERSION main.py " ] || { echo "the archive must contain exactly main.py and VERSION, found: $list"; exit 1; }
h1=$(sha256sum "$f" | cut -d' ' -f1)
rm -rf "$T/w/dist"; touch -d '2021-05-05 10:00' "$T/w/main.py" "$T/w/VERSION"
mk build
h2=$(sha256sum "$f" | cut -d' ' -f1)
[ "$h1" = "$h2" ] || { echo "the build is not reproducible: building the same source twice must give the same archive (fix mtime, owner and sort order in tar, and use gzip -n)"; exit 1; }
exit 0
