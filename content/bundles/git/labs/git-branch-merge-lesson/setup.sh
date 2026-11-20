umask 000
git config --global init.defaultBranch main
git config --global safe.directory '*'
git config --global user.name "Lab Student"
git config --global user.email "student@lab.local"
rm -rf /home/labuser/work/shop
mkdir /home/labuser/work/shop && cd /home/labuser/work/shop
git init -q
M() { git add -A; GIT_AUTHOR_NAME="Maya Lead" GIT_AUTHOR_EMAIL=maya@example.com GIT_COMMITTER_NAME="Maya Lead" GIT_COMMITTER_EMAIL=maya@example.com GIT_AUTHOR_DATE="$1T10:00:00+0000" GIT_COMMITTER_DATE="$1T10:00:00+0000" git commit -q -m "$2"; }
echo "# Shop" > README.md; M 2024-02-01 "Initial commit"
echo "apple" > products.txt; M 2024-02-02 "Add product list"
echo "pay" > checkout.txt; M 2024-02-03 "Add checkout"
git switch -q -c feature/cart
echo "cart" > cart.txt; M 2024-02-04 "Add cart file"
echo "cart total" >> cart.txt; M 2024-02-05 "Add cart totals"
git switch -q main
chmod -R a+rwX /home/labuser/work/shop
