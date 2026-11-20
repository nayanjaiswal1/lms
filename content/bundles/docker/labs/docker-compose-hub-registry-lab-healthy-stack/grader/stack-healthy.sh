test "$(docker inspect -f '{{.State.Health.Status}}' stack-api-1 2>/dev/null)" = healthy && test "$(docker inspect -f '{{.State.Running}}' stack-web-1 2>/dev/null)" = true
