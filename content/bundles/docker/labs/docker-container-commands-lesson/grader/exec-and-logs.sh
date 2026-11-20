docker exec myserver test -f /tmp/hello.txt && docker exec myserver grep -q hello /tmp/hello.txt
