cd ~/work && grep -- '-j ACCEPT' rules.v4 | grep -- '--dport' | grep -v -- ' -s ' | grep -v 'dport 443' | grep -o 'dport [0-9]*' | cut -d' ' -f2 > answers/exposed.txt
