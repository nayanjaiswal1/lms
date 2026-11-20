cd ~/work/fixit
git branch feature/export "$(git reflog --format='%h %gs' | grep 'commit: Add CSV export' | head -1 | cut -d' ' -f1)"
