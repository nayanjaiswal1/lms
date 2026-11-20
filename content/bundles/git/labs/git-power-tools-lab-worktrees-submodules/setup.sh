umask 000
git config --global init.defaultBranch main
git config --global safe.directory '*'
git config --global user.name "Lab Student"
git config --global user.email "student@lab.local"
w=/home/labuser/work; s=/home/labuser/srv/git
rm -rf $w/shop $w/shop-hotfix $w/big-shallow $s/ui-lib.git $s/big.git /tmp/seed
mkdir -p $s
M() { git add -A; GIT_AUTHOR_NAME="Maya Lead" GIT_AUTHOR_EMAIL=maya@example.com GIT_COMMITTER_NAME="Maya Lead" GIT_COMMITTER_EMAIL=maya@example.com GIT_AUTHOR_DATE="$1T10:00:00+0000" GIT_COMMITTER_DATE="$1T10:00:00+0000" git commit -q -m "$2"; }
git init -q /tmp/seed && cd /tmp/seed
echo "button v1" > button.css; M 2024-10-01 "UI lib v1"
echo "button v2" > button.css; M 2024-10-02 "UI lib v2"
git init -q --bare $s/ui-lib.git && git push -q $s/ui-lib.git main
git --git-dir=$s/ui-lib.git symbolic-ref HEAD refs/heads/main
cd / && rm -rf /tmp/seed && git init -q /tmp/seed && cd /tmp/seed
for i in 1 2 3 4 5; do echo "data $i" > data.txt; M 2024-10-0$i "Big repo commit $i"; done
git init -q --bare $s/big.git && git push -q $s/big.git main
git --git-dir=$s/big.git symbolic-ref HEAD refs/heads/main
cd / && rm -rf /tmp/seed
mkdir -p $w/shop && cd $w/shop && git init -q
echo "# Shop" > README.md; echo "price=9.9" > price.txt; M 2024-10-01 "Initial shop"
echo "checkout" > checkout.txt; M 2024-10-02 "Add checkout"
git switch -q -c feature/coupons
echo "coupons draft" > coupons.txt; M 2024-10-03 "Start coupons"
echo "half-finished coupon rules" >> coupons.txt
