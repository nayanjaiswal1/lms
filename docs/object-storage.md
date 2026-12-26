# Object storage: move to RustFS, check it, go back, change keys

Uploaded files (course files, lesson videos, avatars, lab bundles) live in an object store inside the cluster. The live site
uses [RustFS](https://github.com/rustfs/rustfs) since 26 December 2026. The MinIO it used before, which speaks the same S3 language, still
runs beside it as the way back. This page is how the files were moved without taking the site down, how to go back, and how to
change keys.

Three words used below: a **bucket** is a top-level folder in the store, the **root key** opens everything, the **app key** opens
only the app's own buckets.

| Bucket | Holds | Who can read it |
|---|---|---|
| `mindforge` | avatars, course and group images, documents | anyone with the link |
| `mindforge-private` | lab bundles, recordings, organization exports | only the app |
| `mindforge-videos` | lesson videos | only through links that expire |

How it fits together: the app only knows the address `minio:9000`. The chart value `objectStore.engine` decides which store
answers there. Both can run at once, each with its own disk (`data-minio-0`, `data-rustfs-0`). The app keeps its `MINIO_*`
settings whichever store runs.

| Chart value | Default | Meaning |
|---|---|---|
| `objectStore.engine` | `minio` | the store the app and the public file links use |
| `rustfs.enabled` | `false` | run RustFS |
| `minio.enabled` | `true` | run MinIO; `false` stops it and keeps its disk |

## Move

Do the whole list on [staging](staging.md) first. `bash scripts/move-object-store.sh <stage|ideapad> switch-help` prints it with
the exact commands. Change one thing per deploy, so a deploy that fails goes back to something that works.

1. **Start RustFS beside MinIO.** Set `rustfs.enabled: true` in `k8s/chart/mindforge/values-ideapad.yaml`, merge, deploy
   (`bash scripts/deploy-by-hand.sh`). The app does not notice.
2. **Copy and compare.** On the ideapad, in the deploy checkout:
   ```bash
   bash scripts/move-object-store.sh ideapad copy
   bash scripts/move-object-store.sh ideapad verify
   ```
   If the copy stops halfway, run it again: it skips what is already there. It never deletes from MinIO.
3. **Switch the app.** Set `objectStore.engine: rustfs` as well, merge, deploy.
4. **Copy and compare once more, straight away.** This adds files uploaded to MinIO while the deploy ran. After the switch
   `copy` only adds what RustFS lacks, so it cannot overwrite anything newer. Do not run it days later: it would bring back
   files people have deleted since.
5. **Give the app its own key.**
   ```bash
   bash scripts/move-object-store.sh ideapad app-key          # creates the key, writes it to k8s/secrets.ideapad.env
   # deploy
   bash scripts/move-object-store.sh ideapad drop-old-keys
   ```
6. **Point the nightly backup at RustFS.** `db-backup.sh` (private `ideapad-config` repo, installed as `~/db-backup.sh`) reads the
   pod `minio-0`. Change it to `rustfs-0`; the folder stays `/data`. **Until then new files are not backed up off site.**

The staging check before each deploy reads `values-stage.yaml`: set the same values there, so it tests the store the live site uses.

After two quiet weeks set `minio.enabled: false` and deploy. The pod goes, the disk `data-minio-0` stays. Deleting that disk is a
separate decision by hand, and it ends the way back.

## Check

`verify` prints the number of objects and bytes per bucket for both stores, then reads every object from both and compares file
type and SHA-256. It ends with `OK: everything on minio is on rustfs, byte for byte`, or lists each difference and fails.
It reads every file, one after the other. The live site had about 3,500 files (63 MB) in December 2026; expect ten minutes or more.

By hand, on the live site: open a profile picture, play a lesson video, upload a course image, start a lab. To see which store the
app uses: `kubectl -n mindforge get service minio -o jsonpath='{.spec.selector.app}'`.

## Go back

Works at any time while MinIO still runs.

1. `bash scripts/move-object-store.sh ideapad copy-back`: files uploaded since the switch are added to MinIO, then compared.
   It removes nothing there, so files deleted since the switch exist again on MinIO.
2. Only if step 5 of the move was done: MinIO does not know the app key. In `k8s/secrets.ideapad.env` set `MINIO_ACCESS_KEY` and
   `MINIO_SECRET_KEY` back to the values of `MINIO_ROOT_USER` and `MINIO_ROOT_PASSWORD`. For the same reason a plain
   `helm rollback` to a release from before the switch is not enough once the app key is in use.
3. Set `objectStore.engine: minio`, merge, deploy, and run `copy-back` once more straight away for files uploaded during that
   deploy. To try the move again later, start at step 2: `copy` then makes RustFS match MinIO exactly.

If MinIO was already stopped, first set `minio.enabled: true` and deploy; its disk still holds the files from the day of the switch.

## Change keys

| Key | How |
|---|---|
| App key | `app-key`, deploy, `drop-old-keys`. The old key works until the last command, so nothing breaks in between |
| Root key | change `MINIO_ROOT_USER` / `MINIO_ROOT_PASSWORD` in `k8s/secrets.<env>.env`, deploy. Both stores restart with it. If the app still uses the root key, change `MINIO_ACCESS_KEY` / `MINIO_SECRET_KEY` to match in the same edit. App keys are not affected |

The app key may list, read, write and delete files in the three buckets. It cannot create or delete buckets, change who may read
them, see other buckets or manage users. `app-key` tests that before it writes the key, and removes the key again if a test
fails. A new bucket therefore has to be created with the root key, and `app-key` run again with the bucket added to it.

Sources, RustFS 1.0.7 and its command-line tool `rc` 0.1.38 (inside the RustFS image):
[users and policies](https://github.com/rustfs/cli/blob/v0.1.38/docs/reference/rc/admin.md),
[root key only changes with a restart](https://github.com/rustfs/rustfs/blob/1.0.7/docs/operations/two-factor-auth.md#root-credentials-cannot-be-changed-at-runtime).
RustFS keeps users and their secrets on its own disk unencrypted unless `RUSTFS_IAM_MASTER_KEY` is set. We do not set it: whoever
can read that disk can already read the files.

## Storage limit per organization

Every plan for organizations has a limit in bytes (`storage_bytes`: Starter 5 GB, Growth 50 GB, edited on the platform pricing page).
Course files, lesson videos and group images count, and an upload that would pass the limit is refused before the file is stored.
Details: [entitlements.md](entitlements.md#org-course-file-storage-storage_bytes). Not counted for the organization: avatars (one per
person, 5 MB) and captures (own limit per person, `CAPTURE_STORAGE_QUOTA_BYTES`).

## Details worth knowing

- Both stores start with the same root key, so the copy needs no extra secret. It runs inside the RustFS pod; no file leaves the
  cluster.
- The copy keeps the file type and the content. It does not keep old versions or custom labels; the app uses neither.
- If the bucket already exists the app does not set the "anyone with the link" rule, so `copy` carries that rule over.
- On the ideapad the RustFS image comes from the local registry, mirrored by digest in `scripts/ensure-infra-images.sh`. To
  upgrade, change the digest in `values.yaml` and the tag in `values-ideapad.yaml` together, and the version in the e2e workflow.
