cd /home/labuser/work/day-20/calc
git revert --abort >/dev/null 2>&1 || true
git switch -q main
git reset -q --hard 729bf1bb3d9b71b465a1b228215b571690b640da
git revert --no-edit f85c5b271553887370965be92f78e6c7eb9f7fd3 >/dev/null
