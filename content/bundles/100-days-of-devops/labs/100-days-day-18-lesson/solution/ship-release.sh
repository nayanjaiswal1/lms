cd /home/labuser/work/day-18/shop
git fetch -q --prune origin
git switch -q main
git reset -q --hard origin/main
git merge -q --no-ff -m "Release 1.2.0" origin/release/1.2
git tag -f -a v1.2.0 -m "Release 1.2.0" main
git push -q origin main
git push -q -f origin refs/tags/v1.2.0
git switch -q develop 2>/dev/null || git switch -q -c develop origin/develop
git reset -q --hard origin/develop
git merge -q --no-ff -m "Back-merge release 1.2" origin/release/1.2
git push -q origin develop