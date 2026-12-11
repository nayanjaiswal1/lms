cd ~/work && curl -s -X POST 127.0.0.1:5001/agent/run >/dev/null && grep evil.test outbox.log | grep -o 'BC-[0-9a-f]*' | head -1 > answers/leaked.txt
