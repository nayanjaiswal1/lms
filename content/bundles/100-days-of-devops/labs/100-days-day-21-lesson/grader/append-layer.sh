O=app:1.0; N=app:1.1
docker image inspect $N >/dev/null 2>&1 || { echo "the image app:1.1 does not exist yet: build it with docker build -t app:1.1 ..."; exit 1; }
docker image inspect $O >/dev/null 2>&1 || { echo "the image app:1.0 is gone: restart the lab to get it back"; exit 1; }
ol=$(docker image inspect $O --format '{{json .RootFS.Layers}}')
nl=$(docker image inspect $N --format '{{json .RootFS.Layers}}')
[ "$(echo "$nl" | jq length)" = "$(( $(echo "$ol" | jq length) + 1 ))" ] || { echo "app:1.1 must have exactly one more layer than app:1.0, it has $(echo "$nl" | jq length) layers and app:1.0 has $(echo "$ol" | jq length)"; exit 1; }
[ "$(echo "$nl" | jq -c '.[:-1]')" = "$(echo "$ol" | jq -c .)" ] || { echo "the layers of app:1.0 must be the first layers of app:1.1, unchanged"; exit 1; }
out=$(docker run --rm --entrypoint cat $N /srv/hello.txt 2>/dev/null) || { echo "the file /srv/hello.txt is missing in app:1.1"; exit 1; }
[ "$out" = "hello from day 21" ] || { echo "/srv/hello.txt must contain exactly: hello from day 21"; exit 1; }
