cd ~/work/ledger
git cherry-pick "$(git log --format=%h --grep='^Add audit summary$' -1 feature/audit)"
