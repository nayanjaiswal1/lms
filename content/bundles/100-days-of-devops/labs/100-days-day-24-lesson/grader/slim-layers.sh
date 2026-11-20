D=/home/labuser/work/day-24; F=$D/size/Dockerfile
out=$(hadolint --no-color --failure-threshold info "$F" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
tag=mf24-slim-$$; trap 'docker rmi -f "$tag" >/dev/null 2>&1' EXIT
docker build -q -t "$tag" -f "$F" "$D/size" >/dev/null 2>&1 || { echo "docker build of size/ fails"; exit 1; }
base=$(docker image inspect alpine:3.20 --format '{{.Size}}'); sz=$(docker image inspect "$tag" --format '{{.Size}}')
limit=$((base + 15000000 + 2000000))
[ "$sz" -le "$limit" ] || { echo "the image is $((sz/1000000)) MB, expected at most $((limit/1000000)) MB: temporary files are still stored in a layer (see docker history)"; exit 1; }
info=$(docker run --rm --entrypoint sh "$tag" -c 'cat /etc/alpine-release; stat -c %s /opt/tool/tool.bin; ls -A /tmp | wc -l; sha256sum < /opt/tool/tool.bin' 2>&1) || { echo "cannot read /opt/tool/tool.bin in the image"; exit 1; }
echo "$info" | sed -n 1p | grep -q '^3\.20' || { echo "keep FROM alpine:3.20"; exit 1; }
[ "$(echo "$info" | sed -n 2p)" = 15000000 ] || { echo "/opt/tool/tool.bin must be the 15,000,000 byte file"; exit 1; }
[ "$(echo "$info" | sed -n 3p)" = 0 ] || { echo "/tmp must be empty in the image"; exit 1; }
[ "$(echo "$info" | sed -n 4p | cut -d' ' -f1)" = "$(head -c 15000000 /dev/zero | sha256sum | cut -d' ' -f1)" ] || { echo "/opt/tool/tool.bin has the wrong content"; exit 1; }
