Extend `deploy.sh`: when the new version does not become healthy (it crashes at start, or it runs but `/healthz` does not answer 200) it must **go back automatically**:

- stop the failed process, point `current` back at the previous release, start that release, and wait until it is healthy again;
- print `deploy of <version> failed, rolled back to <previous>` and exit **1**;
- keep the failed release directory for the post-mortem.

Try it with `./deploy.sh artifacts/app-1.0.0.tar.gz` then `./deploy.sh artifacts/app-2.0.0-broken.tar.gz`. The check deploys an artifact that crashes and one that stays up but is unhealthy, and expects the previous version to be serving when the script returns.
