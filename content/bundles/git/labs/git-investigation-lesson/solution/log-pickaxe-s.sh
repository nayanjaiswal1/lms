cd ~/work/inventory
s=$(git log -S LEGACY_FLAG --format=%s -1)
printf 'legacy_removed_in=%s\n' "$s" >> ~/work/answers.txt
