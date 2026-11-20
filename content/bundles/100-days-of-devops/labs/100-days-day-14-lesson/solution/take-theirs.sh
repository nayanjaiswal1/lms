cd /home/labuser/work/day-14/config
git merge --abort 2>/dev/null || true
git rebase --abort 2>/dev/null || true
git switch -q main
git reset -q --hard "$(git log --first-parent --merges --format=%H --grep='feature/timeout' -1)"
git merge feature/lock >/dev/null 2>&1 || true
git checkout --theirs deps.lock
git add deps.lock
git commit -q -m "Merge feature/lock"