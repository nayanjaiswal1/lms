r=/home/labuser/work/app
o=$(git -C $r ls-remote origin refs/heads/main | cut -f1)
[ "$(git -C $r rev-parse main)" = "$o" ] &&
git -C $r log origin/main --format=%s | grep -qx "Add notes.txt" &&
git -C $r log origin/main --format=%s | grep -qx "Teammate: add changelog" &&
[ -z "$(git -C $r status --porcelain)" ]
