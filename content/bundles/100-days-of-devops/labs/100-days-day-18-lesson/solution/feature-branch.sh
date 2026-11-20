cd /home/labuser/work/day-18/shop
git fetch -q origin
if ! git rev-parse -q --verify refs/heads/feature/cart >/dev/null; then
  git switch -q -c feature/cart origin/develop
  echo "cart: empty" > cart.txt
  git add cart.txt
  git commit -q -m "Add cart"
fi
git switch -q feature/cart
git push -q -f -u origin feature/cart
