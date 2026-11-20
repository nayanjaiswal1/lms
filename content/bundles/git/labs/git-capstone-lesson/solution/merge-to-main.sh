cd ~/work/storefront
git switch main
git pull --no-rebase
git merge --no-ff --no-edit -m "Merge feature/discount-banner" feature/discount-banner
git push
