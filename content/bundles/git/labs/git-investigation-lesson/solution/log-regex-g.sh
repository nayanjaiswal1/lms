cd ~/work/inventory
s=$(git log -G 'timeout=' --format=%s -1)
printf 'timeout_changed_in=%s\n' "$s" >> ~/work/answers.txt
