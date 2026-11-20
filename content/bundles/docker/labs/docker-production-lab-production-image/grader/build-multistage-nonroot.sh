docker image inspect webapp:1.0 >/dev/null 2>&1 \
  && test "$(docker image inspect -f '{{.Config.User}}' webapp:1.0)" = "1000:1000" \
  && test -n "$(docker image inspect -f '{{if .Config.Healthcheck}}yes{{end}}' webapp:1.0)" \
  && ! docker run --rm --network host --entrypoint sh webapp:1.0 -c 'test -e /sbin/apk' \
  && docker run --rm --network host --entrypoint cat webapp:1.0 /www/index.html | grep -q "multi-stage ok"
