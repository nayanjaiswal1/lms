cd ~/work/storefront
git switch feature/discount-banner
git rebase origin/main || true
printf 'GREETING="Hello, welcome to the store"\nround() { echo $(( ($1 + 5) / 10 * 10 )); }\n' > app.sh
git add app.sh
GIT_EDITOR=true git rebase --continue
