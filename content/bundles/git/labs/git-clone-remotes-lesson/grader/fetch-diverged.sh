r=/home/labuser/work/app
o=$(git -C $r ls-remote origin refs/heads/main | cut -f1)
[ "$(git -C $r rev-parse origin/main)" = "$o" ] &&
[ "$(git -C $r rev-parse main)" != "$o" ] &&
git -C $r log origin/main --format=%s | grep -qx "Teammate: add changelog" &&
[ "$(git -C $r log main -1 --format=%s)" = "Add notes.txt" ]
