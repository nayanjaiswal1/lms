tr -d '[:space:]' < /home/labuser/work/answers/tls.txt | grep -Eiq '^(TLSv?1\.3)$'
