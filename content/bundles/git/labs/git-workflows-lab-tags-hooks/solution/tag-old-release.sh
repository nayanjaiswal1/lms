cd ~/work/shop-release
git tag -a v2.0.0 -m "Release 2.0.0" "$(git log --format=%h --grep='Finish checkout' -1)"
