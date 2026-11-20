cd /home/labuser/work/day-18/shop
git fetch -q --prune origin
git switch -q develop 2>/dev/null || git switch -q -c develop origin/develop
git reset -q --hard origin/develop
if ! git show origin/develop:cart.txt >/dev/null 2>&1; then
  git merge -q --no-ff -m "Merge feature/cart into develop" feature/cart
  git push -q origin develop
fi
git push -q origin --delete feature/cart 2>/dev/null || true
git branch -D feature/cart 2>/dev/null || true
git fetch -q --prune origin
