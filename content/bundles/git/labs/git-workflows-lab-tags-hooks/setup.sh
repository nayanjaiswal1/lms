umask 000
git config --global init.defaultBranch main
git config --global safe.directory '*'
git config --global user.name "Lab Student"
git config --global user.email "student@lab.local"
rm -rf /home/labuser/work/shop-release /home/labuser/srv/git/shop-release.git /home/labuser/work/describe.txt /tmp/seed
mkdir -p /home/labuser/srv/git
git init -q --bare /home/labuser/srv/git/shop-release.git
git --git-dir=/home/labuser/srv/git/shop-release.git symbolic-ref HEAD refs/heads/main
mkdir -p /home/labuser/work/shop-release && cd /home/labuser/work/shop-release
git init -q
M() { git add -A; GIT_AUTHOR_NAME="Maya Lead" GIT_AUTHOR_EMAIL=maya@example.com GIT_COMMITTER_NAME="Maya Lead" GIT_COMMITTER_EMAIL=maya@example.com GIT_AUTHOR_DATE="$1T10:00:00+0000" GIT_COMMITTER_DATE="$1T10:00:00+0000" git commit -q -m "$2"; }
echo "# Shop" > README.md; M 2024-09-01 "SHOP-1: Initial shop"
echo "cart" > cart.txt; M 2024-09-02 "SHOP-2: Add cart"
echo "checkout" > checkout.txt; M 2024-09-03 "SHOP-3: Finish checkout"
echo "coupons" > coupons.txt; M 2024-09-04 "SHOP-4: Start coupons"
echo "coupon rules" >> coupons.txt; M 2024-09-05 "SHOP-5: Add coupon rules"
git remote add origin /home/labuser/srv/git/shop-release.git
git push -q -u origin main 2>/dev/null
