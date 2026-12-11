cd ~/work && jq -r 'select(.EventID==4625) | .IpAddress' security-events.jsonl | sort | uniq -c | sort -rn | awk 'NR==1{print $2}' > answers/spray-ip.txt
