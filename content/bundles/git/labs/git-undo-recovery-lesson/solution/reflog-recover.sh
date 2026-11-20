cd ~/work/ledger
sha=$(git reflog --format='%h %gs' | grep 'commit: Add April entries' | head -1 | cut -d' ' -f1)
git reset --hard "$sha"
