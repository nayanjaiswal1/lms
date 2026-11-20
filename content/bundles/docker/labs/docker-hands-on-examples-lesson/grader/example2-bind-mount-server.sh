docker run --rm --network host busybox:1.36 wget -qO- --timeout=3 http://127.0.0.1:8000 2>/dev/null | grep -q "Server is up"
