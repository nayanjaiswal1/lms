The image `app:1.0` is already in this lab's Docker daemon. Inspect its layer list and its history, then write two lines to `/home/labuser/work/day-21/layers.txt`:

```
layers=<number of layers in the image>
metadata-steps=<number of history entries that created no layer>
```

Use `docker image inspect app:1.0` (look at `RootFS`), `docker history app:1.0` and `jq`.
