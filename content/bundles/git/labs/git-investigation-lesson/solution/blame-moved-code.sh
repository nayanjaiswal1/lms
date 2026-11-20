cd ~/work/inventory
a=$(git blame -C util.sh | sed -nE '4s/^[^(]*\((.*[^ ]) +[0-9]{4}-.*/\1/p')
printf 'shipping_author=%s\n' "$a" >> ~/work/answers.txt
