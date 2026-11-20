cd /home/labuser/work/day-15/vault
h=$(git reflog --format='%H %gs' | grep -m1 ' commit: Add audit log' | cut -d' ' -f1)
git branch -f rescued "$h"