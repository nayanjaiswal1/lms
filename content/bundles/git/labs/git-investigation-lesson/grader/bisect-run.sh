r=/home/labuser/work/inventory
[ "$(git -C $r log -1 --format=%s "$(cat /home/labuser/work/culprit.txt)")" = "Speed up tax calc" ] &&
[ ! -f $r/.git/BISECT_LOG ] &&
[ "$(git -C $r rev-parse --abbrev-ref HEAD)" = main ]
