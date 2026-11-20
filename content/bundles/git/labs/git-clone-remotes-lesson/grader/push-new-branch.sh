r=/home/labuser/work/app
o=$(git -C $r ls-remote origin refs/heads/feature/search | cut -f1)
[ -n "$o" ] &&
[ "$(git -C $r rev-parse feature/search)" = "$o" ] &&
[ "$(git -C $r rev-parse feature/search@{upstream})" = "$o" ] &&
[ "$(git -C $r log feature/search -1 --format=%s)" = "Add search stub" ]
