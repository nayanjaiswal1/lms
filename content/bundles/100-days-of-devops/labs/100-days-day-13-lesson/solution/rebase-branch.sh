cd /home/labuser/work/day-13/site
git rebase --abort 2>/dev/null || true
git switch -q feature/b
git reset -q --hard 0bcb772e7d0f2682d046188a7711fcaacfa85f68
git rebase -q main
