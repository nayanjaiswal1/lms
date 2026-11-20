cd /home/labuser/work/day-18/shop
git fetch -q --prune origin
git switch -q develop 2>/dev/null || git switch -q -c develop origin/develop
git reset -q --hard origin/develop
if git rev-parse -q --verify refs/heads/release/1.2 >/dev/null; then
  git switch -q release/1.2
else
  git switch -q -c release/1.2 develop
fi
if [ "$(cat VERSION)" != 1.2.0 ]; then
  echo 1.2.0 > VERSION
  git commit -q -am "Bump version to 1.2.0"
fi
git push -q -f -u origin release/1.2
