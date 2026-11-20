! docker ps -a --filter name=tempbox --format '{{.Names}}' | grep -q tempbox \
  && docker events --since 6h --until "$(( $(date +%s) + 1 ))" --filter type=container --filter event=destroy --format '{{.Actor.Attributes.name}}' | grep -qx tempbox
