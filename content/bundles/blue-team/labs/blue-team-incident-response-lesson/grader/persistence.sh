[ "$(tr -d ' \r' < /home/labuser/work/answers/persistence.txt | grep -v '^$' | sort | tr '\n' ' ')" = '/etc/passwd /home/deploy/.ssh/authorized_keys /var/spool/cron/crontabs/deploy ' ]
