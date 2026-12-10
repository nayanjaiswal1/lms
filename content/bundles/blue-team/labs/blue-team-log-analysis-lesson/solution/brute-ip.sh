cd ~/work && grep 'Failed password' logs/auth.log | grep -oE 'from [0-9.]+' | sort | uniq -c | sort -rn | awk 'NR==1{print $3}' > answers/brute-ip.txt
