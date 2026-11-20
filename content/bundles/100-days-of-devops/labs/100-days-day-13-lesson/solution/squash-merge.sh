cd /home/labuser/work/day-13/site
git merge --abort 2>/dev/null || true
git switch -q main
git reset -q --hard "$(git log --first-parent --merges --format=%H --grep='feature/a' -1)"
git merge -q --squash feature/c
git commit -q -m "Add search"