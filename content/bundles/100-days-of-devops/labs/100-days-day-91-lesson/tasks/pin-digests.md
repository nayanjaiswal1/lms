A tag like `nginx:1.27` can be moved to different content tomorrow. A digest cannot. The file `digests.txt` lists the digests that were looked up on the registry for each `name:tag`.

Rewrite every image in `deploy/Dockerfile` (the `FROM` lines) and `deploy/stack.yaml` (the `image:` lines) as `name:tag@sha256:...` with the matching digest from `digests.txt`. Keep the tag in front of the digest so humans can still read it. Use the right digest for each image.
