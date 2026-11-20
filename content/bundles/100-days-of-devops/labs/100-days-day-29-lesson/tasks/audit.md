The image `app:1.0` is on this machine (`docker images`). Review it as a security engineer, using only `docker` (`image inspect`, `history`, `save`), `jq` and `tar`, and write every finding to `/home/labuser/work/day-29/audit.txt`, one per line, in this exact form:

```
user=root
secret-env=<NAME of an environment variable that holds a secret>
secret-file=<path of a secret file inside a layer>
```

Report only real findings: a line that is not a finding fails the check, and so does a missing one. The secret file is not in the final filesystem, so `docker run` will not show it.
