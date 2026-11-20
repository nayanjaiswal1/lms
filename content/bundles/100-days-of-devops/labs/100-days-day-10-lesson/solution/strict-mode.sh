f=/home/labuser/work/day-10/build.sh
grep -q '^set -euo pipefail' "$f" || sed -i '1a set -euo pipefail' "$f"