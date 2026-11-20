docker ps --filter name=myserver --filter status=running --format '{{.Image}}' | grep -q nginx
