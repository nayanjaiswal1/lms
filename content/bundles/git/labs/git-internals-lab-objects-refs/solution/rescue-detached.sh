cd ~/work/vault
git branch rescued "$(git reflog --format='%h %gs' | grep 'commit: Detached experiment' | head -1 | cut -d' ' -f1)"