cd ~/work/inventory
a=$(git blame -L1,1 --porcelain tax.sh | sed -n 's/^author //p')
printf 'rate_author=%s\n' "$a" >> ~/work/answers.txt
