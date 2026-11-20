r=/home/labuser/work/vault
[ "$(git -C $r log -1 --format=%s rescued 2>/dev/null)" = "Detached experiment" ] &&
git -C $r show rescued:experiment.txt | grep -qx experiment
