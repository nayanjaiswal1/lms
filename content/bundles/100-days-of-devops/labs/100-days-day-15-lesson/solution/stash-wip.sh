cd /home/labuser/work/day-15/vault
git stash pop -q 2>/dev/null || true
git stash push -q -u -m "wip: experiment" || true
