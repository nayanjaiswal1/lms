The chart in `inventory/` was published without testing. Installing it as is fails or produces a service that reaches nothing. Find the mistakes with `helm lint`, `helm template` and `kubectl`, fix the **chart files** (not the cluster objects, and no `--set` workarounds) and install it as the release `inventory` in namespace `d43`.

The result must run 2 replicas of `nginx:1.27`, and the Service must have endpoints.
