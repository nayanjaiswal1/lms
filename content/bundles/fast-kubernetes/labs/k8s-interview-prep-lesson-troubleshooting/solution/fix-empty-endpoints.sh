kubectl patch service catalog -n shop -p '{"spec":{"selector":{"app":"catalog"}}}'
