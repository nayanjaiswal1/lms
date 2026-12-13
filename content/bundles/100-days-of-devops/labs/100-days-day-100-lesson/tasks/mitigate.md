Restore service now, with the tools you built. The check calls the live service: the requests that were failing must succeed again, the running process must not be the bad release, failures must stop being logged, and the bad release's folder under `releases/` must stay on disk for the postmortem.

You have `./deploy.sh ARTIFACT` and the artifacts in `artifacts/`. The permanent fix in the code comes later; first stop the damage with the smallest safe action.
