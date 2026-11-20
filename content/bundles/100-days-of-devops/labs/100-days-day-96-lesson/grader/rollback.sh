cd /home/labuser/work/day-96 || exit 1
[ -x rollback.sh ] || { echo "rollback.sh is missing or not executable"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
cp rollback.sh "$T/"; cp .orig/health.sh "$T/health.sh"
mk() { # mk ROOT CURRENT name:status...
  local root=$1 cur=$2; shift 2
  mkdir -p "$root/releases"
  for s in "$@"; do mkdir -p "$root/releases/${s%%:*}"; echo "${s#*:}" > "$root/releases/${s%%:*}/STATUS"; done
  ln -sfn "releases/$cur" "$root/current"
}
run() { (cd "$T" && ./rollback.sh "$1" 2>&1); }
want() { # want ROOT expected-current expected-exit
  local out rc; out=$(run "$1"); rc=$?
  [ "$rc" = "$3" ] || { echo "$4: expected exit $3, got $rc ($out)"; exit 1; }
  [ "$(basename "$(readlink "$1/current")")" = "$2" ] || { echo "$4: current points at $(readlink "$1/current"), expected releases/$2"; exit 1; }
  [ -d "$1/current/" ] || { echo "$4: current is a dangling link"; exit 1; }
}
mk "$T/a" v2.0 v1.2:healthy v1.9:healthy v1.10:healthy v2.0:broken
want "$T/a" v1.10 0 "newest healthy older release (v1.10 is newer than v1.9: use version order)"
ln -sfn releases/v2.0 "$T/a/current"
run "$T/a" | grep -q "rolled back v2.0 -> v1.10" || { echo "print: rolled back OLD -> NEW (for example: rolled back v2.0 -> v1.10)"; exit 1; }
[ "$(ls "$T/a" | sort | tr '\n' ' ')" = "current releases " ] || { echo "rollback.sh left extra files in the release root: $(ls "$T/a" | tr '\n' ' ')"; exit 1; }
[ "$(ls "$T/a/releases" | wc -l)" = 4 ] || { echo "rollback.sh must never delete releases"; exit 1; }
mk "$T/b" v2.0 v1.2:healthy v1.9:broken v1.10:broken v2.0:broken
want "$T/b" v1.2 0 "skip broken releases"
mk "$T/c" v2.0 v1.2:broken v1.9:broken v1.10:broken v2.0:broken
want "$T/c" v2.0 1 "no healthy release: leave current alone and exit 1"
mk "$T/d" v1.2 v1.2:healthy v1.9:healthy v2.0:healthy
want "$T/d" v1.2 1 "oldest release has nothing to go back to"
mk "$T/e" v1.9 v1.2:healthy v1.9:healthy v1.10:healthy v2.0:healthy
want "$T/e" v1.2 0 "only older releases count (never roll forward)"
