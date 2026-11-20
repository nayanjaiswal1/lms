cd /home/labuser/work/day-15/vault
echo 1.0.1 > VERSION
git commit -q -m "Hotfix: bump version" VERSION || true
if [ -n "$(git stash list)" ]; then git stash pop -q; fi
