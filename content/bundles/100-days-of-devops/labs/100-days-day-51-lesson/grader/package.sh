R=pkg-lab; D=/home/labuser/work/day-51
ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
cd $D/$R
[ -x scripts/package.sh ] || { echo "scripts/package.sh must exist and be executable"; exit 1; }
git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
[ -z "$(git status --porcelain)" ] || { echo "commit all changes before the check"; exit 1; }
T=$(mktemp -d); trap 'rm -rf $T' EXIT
V=$(cat VERSION)
build() { rm -rf "$1" && git clone -q "$D/$R" "$1" && (cd "$1" && ./scripts/package.sh >/dev/null 2>&1); }
build $T/a || { echo "scripts/package.sh failed in a fresh clone"; exit 1; }
build $T/b || { echo "scripts/package.sh failed in a second fresh clone"; exit 1; }
find $T/b -type f -not -path '*/.git/*' -exec touch -d '2031-05-05 05:05:05' {} +
(cd $T/b && rm -rf dist && ./scripts/package.sh >/dev/null 2>&1)
F=dist/app-$V.tar.gz
[ -f $T/a/$F ] && [ -f $T/a/dist/SHA256SUMS ] || { echo "dist/app-$V.tar.gz and dist/SHA256SUMS must be created"; exit 1; }
[ "$(sha256sum < $T/a/$F)" = "$(sha256sum < $T/b/$F)" ] || { echo "the package is not reproducible: two builds differ (sort the files, fix --mtime/--owner/--group, use gzip -n)"; exit 1; }
(cd $T/a/dist && sha256sum -c SHA256SUMS >/dev/null 2>&1) || { echo "SHA256SUMS does not match the package"; exit 1; }
tar tzf $T/a/$F | grep -q 'src/app.sh$' && tar tzf $T/a/$F | grep -q 'VERSION$' || { echo "the package must contain src/ and VERSION"; exit 1; }
git clone -q "$D/$R" $T/c && (cd $T/c && echo 9.9.9 > VERSION && echo changed >> src/README.txt && ./scripts/package.sh >/dev/null 2>&1)
[ -f $T/c/dist/app-9.9.9.tar.gz ] || { echo "package.sh must read the version from VERSION (a changed VERSION gave no dist/app-9.9.9.tar.gz) and build from the current files"; exit 1; }
tar xzOf $T/c/dist/app-9.9.9.tar.gz src/README.txt | grep -q '^changed$' || { echo "the package must contain the current src/ files, not a stored copy"; exit 1; }
J=$(ci-latest $R)
echo "$J" | jq -e '[.runs[]|select(.path|test("pipeline.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green pipeline.yml run for the latest commit: push and wait (ci-status pkg-lab)"; exit 1; }
RID=$(echo "$J" | jq -r '[.runs[]|select(.path|test("pipeline.yml"))][-1].id')
A=$HOME/.ci/artifacts/$RID/dist
[ -f $A/app-$V.tar.gz ] || { echo "the run did not upload the artifact dist with app-$V.tar.gz"; exit 1; }
[ "$(sha256sum < $A/app-$V.tar.gz)" = "$(sha256sum < $T/a/$F)" ] || { echo "the package built in CI differs from the one built locally for the same commit"; exit 1; }
