The Deployment `api` was updated to the image `nginx:1.99-broken` and is the current release. Look at `kubectl rollout history deployment/api`, then return it to the previous good revision with a rollback command (not by deleting it).

It must end up running `nginx:1.25` with both replicas ready.
