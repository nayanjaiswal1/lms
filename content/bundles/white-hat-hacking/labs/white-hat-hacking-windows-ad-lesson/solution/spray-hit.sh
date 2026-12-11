cd ~/work && jq -r 'select(.EventID==4624 and .IpAddress=="10.20.3.66") | .TargetUserName' security-events.jsonl | head -1 > answers/spray-account.txt
