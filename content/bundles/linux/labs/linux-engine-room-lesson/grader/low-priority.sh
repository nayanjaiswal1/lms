p=$(pgrep -u labuser -f '^sleep 3002$' | head -1)
[ -n "$p" ] && [ "$(ps -o ni= -p $p | tr -d ' ')" = 15 ]
