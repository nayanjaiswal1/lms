Update `shop` to `nginx:1.27` as a real rolling update that never goes below three available pods: strategy `RollingUpdate` with `maxSurge: 1` and `maxUnavailable: 0`.

The rollout must finish, and the old ReplicaSet must remain (scaled to zero) so that a rollback is possible. Look at it with `kubectl rollout history deployment/shop`.
