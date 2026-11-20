`/home/labuser/work/day-30/release/compose.yaml` references images in the local registry `localhost:5000/svc`, and neither reference resolves (try `docker compose pull`). Find out which tags and digests really exist and fix the file:

- `web` must use the **newest released version tag** of `svc` (the highest `x.y.z`; `latest` is not a release marker and may be stale)
- `worker` must be pinned by **digest** to exactly the same image as `web`
