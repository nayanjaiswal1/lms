cd ~/work && john --wordlist=wordlist.txt shadow.txt >/dev/null 2>&1; john --show shadow.txt | grep ^ravi: | cut -d: -f2 > answers/ravi-password.txt
