cd ~/work/storefront
git switch feature/discount-banner
GIT_SEQUENCE_EDITOR="sed -i '2,\$s/^pick/fixup/'" git rebase -i origin/main
git commit --amend -m "Add discount banner"
