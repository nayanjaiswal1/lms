p=$(pgrep -u labuser -f '^sleep 3001$' | head -1)
[ -n "$p" ] && [ "$(ps -o ni= -p $p | tr -d ' ')" = 5 ]
