[ "$(tr -d '[:space:]\"' < /home/labuser/work/answers/ssrf-secret.txt | sed 's/^SecretAccessKey://')" = 'FLAG{ssrf-reaches-the-metadata-service}' ]
