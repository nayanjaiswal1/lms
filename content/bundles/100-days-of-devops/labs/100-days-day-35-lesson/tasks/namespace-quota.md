Create the namespace `team-a` with the label `team=a`. In it create the ResourceQuota `pods-quota` that allows at most `3` pods, and run three pods in the namespace (any names, image `nginx:1.27`).

A fourth pod must then be refused. You can try it: `kubectl run extra -n team-a --image=nginx:1.27` should fail with "exceeded quota".
