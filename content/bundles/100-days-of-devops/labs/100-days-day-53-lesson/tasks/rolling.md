Write `deploy/rolling.sh` (executable). Usage: `ROOT=<dir> deploy/rolling.sh VERSION SERVER...`. It sources `lib.sh` from its own directory and updates the servers **one at a time, in the order given**:

- remember the server's current version (`current`), `deploy_to` the new version, then check `healthy`;
- if the server is not healthy: put the old version back with `deploy_to`, print a message, **stop** (the remaining servers are never touched) and exit with status 1;
- when every server is healthy, exit with 0.

Do not check the server again after rolling it back. Commit and push the script.
