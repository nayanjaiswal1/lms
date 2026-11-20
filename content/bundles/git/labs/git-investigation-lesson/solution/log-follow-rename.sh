cd ~/work/inventory
s=$(git log --follow --format=%s -- pricing.sh | tail -1)
printf 'pricing_origin=%s\n' "$s" >> ~/work/answers.txt
