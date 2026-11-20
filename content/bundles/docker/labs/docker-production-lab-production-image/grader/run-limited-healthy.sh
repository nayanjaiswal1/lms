# A daemon without cgroup memory/CPU support (some rootless setups) discards
# limits with a warning, so only check the limits it can actually enforce.
test "$(docker inspect -f '{{.State.Health.Status}}' webapp 2>/dev/null)" = healthy \
  && test "$(docker inspect -f '{{.HostConfig.ReadonlyRootfs}}' webapp)" = true \
  && { [ "$(docker info -f '{{.MemoryLimit}}')" != true ] || test "$(docker inspect -f '{{.HostConfig.Memory}}' webapp)" = 67108864; } \
  && { [ "$(docker info -f '{{.CPUCfsQuota}}')" != true ] || test "$(docker inspect -f '{{.HostConfig.NanoCpus}}' webapp)" = 500000000; }
