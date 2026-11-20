Build the image `app:1.1` on top of `app:1.0`: add one file `/srv/hello.txt` containing the text `hello from day 21` (a two-line Dockerfile with `FROM` and `COPY` is enough; keep it anywhere under `/home/labuser/work/day-21`).

The result must have exactly one more layer than `app:1.0`, and the layers of `app:1.0` must be unchanged (same digests).
