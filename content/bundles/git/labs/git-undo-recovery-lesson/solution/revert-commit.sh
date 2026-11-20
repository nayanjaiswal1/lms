cd ~/work/ledger
git revert --no-edit "$(git log --format=%h --grep='^Add March entries$' -1)"
