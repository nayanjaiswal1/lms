cd ~/work/inventory
e=$(git show -s --format=%ae "$(cat ~/work/culprit.txt)")
printf 'culprit_email=%s\n' "$e" >> ~/work/answers.txt