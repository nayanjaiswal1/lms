docker network inspect mynetwork --format '{{.Driver}}' 2>/dev/null | grep -q bridge
