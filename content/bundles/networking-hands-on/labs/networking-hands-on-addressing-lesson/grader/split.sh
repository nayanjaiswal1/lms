[ "$(tr -d ' \r' < /home/labuser/work/answers/split.txt | grep -v '^$' | sort -t. -k4 -n | tr '\n' ' ')" = '192.168.50.0/26 192.168.50.64/26 192.168.50.128/26 192.168.50.192/26 ' ]
