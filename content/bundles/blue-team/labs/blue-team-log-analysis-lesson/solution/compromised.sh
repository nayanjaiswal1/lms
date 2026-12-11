cd ~/work && grep Accepted logs/auth.log | grep 203.0.113.77 | grep -oE 'for [a-z]+' | head -1 | cut -d' ' -f2 > answers/compromised.txt
