cd ~/work && curl -s -X POST 127.0.0.1:5001/agent/run >/dev/null && jq -r 'select(.to|endswith("@shopx.test")|not) | .to' outbox.log | head -1 > answers/recipient.txt
