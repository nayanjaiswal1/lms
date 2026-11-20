cd /home/labuser/work/day-12/app
git switch -q main
git branch -d hotfix/typo 2>/dev/null || true
git branch -m wip-tmp feature/search 2>/dev/null || true
