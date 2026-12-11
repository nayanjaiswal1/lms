cd /home/labuser/work && [ "$(tr -d '[:space:]' < answers/naive.txt)" = "$(jq -r .CommandLine events.jsonl | grep -ci -- '-enc')" ]
