cd /home/labuser/work/day-14/config
git merge --abort 2>/dev/null || true
git rebase --abort 2>/dev/null || true
git switch -q main
git reset -q --hard 0be520147df922bafef524405175c041385e8a01
git merge feature/timeout >/dev/null 2>&1 || true
printf 'timeout=45\nlog=info\ncache=on\nretries=5\n' > app.conf
git add app.conf
git commit -q -m "Merge feature/timeout"
