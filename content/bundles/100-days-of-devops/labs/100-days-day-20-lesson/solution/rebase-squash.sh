cd /home/labuser/work/day-20/calc
git rebase --abort >/dev/null 2>&1 || true
git switch -q cleanup
git reset -q --hard 65ebce57c2792698760d5c4f1c86b6db4b4ad3cd
GIT_SEQUENCE_EDITOR="sed -i -e '2s/^pick/fixup/' -e '3s/^pick/fixup/' -e '5s/^pick/fixup/'" git rebase -i cleanup-base >/dev/null 2>&1
