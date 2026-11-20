L=/home/labuser/work/day-11/legacy
{
  echo "added-retry=$(git -C "$L" log --diff-filter=A --format=%H -- retry.conf)"
  echo "bob-commits=$(git -C "$L" rev-list --count --author=Bob HEAD)"
  echo "last-app-change=$(git -C "$L" log -1 --format=%s -- app.sh)"
} > /home/labuser/work/day-11/answers.txt
