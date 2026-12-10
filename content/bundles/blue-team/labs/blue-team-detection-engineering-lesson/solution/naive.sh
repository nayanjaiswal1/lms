cd ~/work && jq -r .CommandLine events.jsonl | grep -ci -- '-enc' > answers/naive.txt
