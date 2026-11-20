~/bin/teammate land-bad
cd ~/work/storefront
git pull --no-rebase
git revert --no-edit "$(git log --format=%h --grep='^Switch to experimental rounding$' -1)"
git push