r=/home/labuser/work/shop-release
d=$(git -C $r describe 2>/dev/null) && [ -n "$d" ] &&
[ "$(tr -d '[:space:]' < /home/labuser/work/describe.txt)" = "$d" ]
