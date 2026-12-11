[ "$(tr -d ' \r' < /home/labuser/work/answers/internal.txt | sed 's/\.$//' | grep -v '^$' | sort | tr '\n' ' ')" = 'db-backup.shopx.test jenkins.shopx.test staging.shopx.test ' ]
