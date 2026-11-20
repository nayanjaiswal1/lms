cd ~/work/inventory
a=$(git blame -w -L2,2 --porcelain discount.sh | sed -n 's/^author //p')
printf 'discount_author=%s\n' "$a" >> ~/work/answers.txt
