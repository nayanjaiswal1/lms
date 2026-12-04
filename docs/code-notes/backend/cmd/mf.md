# backend/cmd/mf

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## backfill.go

### `func runBackfill`

Read and build every bundle before the first DB write.

### `func printBackfill`

Backfill aborts if post < pre

## drift.go

### `func runDriftDB`

runDriftDB writes nothing: it needs no --yes, and the target is printed first.

## images.go

### `func manifestImages`

manifestImages lists the lab images a bundle's labs run in, sorted and unique.

### `func runImages`

runImages prints every lab image the bundles under --bundles need, so CI builds exactly what the manifests name.

### `func readImageIDs`

readImageIDs reads "<image name> <image id>" lines (the verified-images record ci-bundle-verify.sh writes);
blank lines and lines starting with # are ignored.

## lint.go

### `func lintTree`

lintTree prints every finding and returns an error when there are any.

## main.go

### `package`

Command mf is the content-bundle CLI (folder format of
internal/contentpipeline/bundle).

## migrate.go

### `const legacyBaselineChecker`

One-shot migration of the lab cache from the old "every image of the bundle" keys to verify.LabKey.
Delete this file (with its call and test) once the first build has migrated the CI host's cache.

It lives outside the checker closure (scripts/checker-id.sh), so pinning the baseline below does not change it.

legacyBaselineChecker is the one checker id old passes are carried to: the verifier that introduced the new keys.
Any later change to a file the id hashes turns the migration off. Carrying bundle-lab passes is sound because on master
go.mod, go.sum and the verifier packages did not change after 59afe92b, and the change that brought the new keys leaves
grading alone (it keys the cache and starts the same images by id). The cmd/coursegen files in the id judge only
recipes, and no recipe pass is carried over.

### `var legacySince`

legacySince bounds the evidence: every old pass written from this time on came from a verifier that judges labs
exactly like the baseline one (the verdict code last changed on 2026-11-21 23:10 IST; the only later commit,
59afe92b, added the per-lab cache). Older passes are not carried over.

### `const legacySkipImage`

legacySkipImage is never carried over: while the old keys were written, ci-lab-artifacts.sh retagged it in a parallel
stage and the old verifier started sandboxes by tag, so an old key does not prove which image actually ran.

### `func migrateLegacyCache`

migrateLegacyCache writes the new key of every container lab of b whose old key, on the images that exist now,
holds a recorded pass. It returns how many it wrote; it never overwrites and leaves the old files alone.
ponytail: the runtime class is taken from this host (old keys did not record it); right for the one CI host.

Evidence: the lab's own old entry, or the old whole-bundle pass of this exact bundle digest.

### `func legacyPass`

legacyPass reads an old cache file; nil when it does not exist, is not a result, or predates legacySince.

a torn file proves nothing

### `func legacyRuntimeID`

legacyRuntimeID is the old cache key suffix: the short ids of every image of the bundle, in image-name order.

## migrate_test.go

### `func TestMigrateLegacyCache`

The migration may only carry a recorded, recent pass to the pinned checker: anything else would turn an
unverified lab into a pass.

by environment

Old per-lab passes exist for "passed" and for the retagged image; "never-passed" has none.

## publish.go

### `func runPublish`

Read every bundle and attestation before the first DB write.

With --all a course may have no result (it is a no-op when unchanged and refused otherwise).

## target.go

### `type target`

target is the database and blob storage a DB-touching subcommand works on.

### `func openTarget`

openTarget connects to DATABASE_URL and the MINIO_* blob storage and prints
them before any write, so a wrong environment is caught here. write (the
command will upload blobs) ensures the bucket; confirmed says --yes or a
rehearsal was given: without it openTarget refuses, after printing the target.

### `func describeDB`

describeDB names a Postgres URL's host and database, never its credentials.

## verify.go

### `func runVerify`

a changed bundle or image re-runs only the labs it touches

### `func writeResult`

writeResult saves a verify result; an empty path means the caller did not ask for one.

### `func labStatus`

labStatus is one lab's progress line: whether it came from the cache, and if it ran, for how long and why.
