# backend/cmd/coursegen

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## blocks.go

### `const defaultBlocksDir, defaultBlocksSQL, uploadTimeout`

Defaults assume invocation from backend/, like the other subcommands.

### `func runBlocks`

runBlocks dispatches `coursegen blocks <action>`.

### `func runBlocksSync`

runBlocksSync validates every content/lab-blocks/**/block.yaml, uploads the
block payloads to the private bundle store, and writes the idempotent SQL
fixture (apply it with scripts/db-seed-courses.sh, which loads
db/fixtures/lab-blocks.generated.sql). SQL out, no direct DB writes.

## blocks_import.go

### `const importTimeout, maxLabsetTarBytes`

maxLabsetTarBytes bounds a labset read from stdin (47 recipes x up to 8
variants x 3 bundles stays well under this).

### `func runBlocksImport`

runBlocksImport imports a CI labset into this environment's database and
private bundle store (labbuild.ImportLabset). "-" reads the labset as a tar
on stdin, so a deploy can stream it into the backend pod:

	tar -C labset -cf - . | kubectl exec -i deploy/backend -- /app/coursegen blocks import --expect-runtime-id ID -

Credentials are the backend's own: DATABASE_URL and MINIO_* from the
environment (and, run from backend/ on a dev box, backend/.env exactly like
cmd/server).

same as cmd/server: optional .env, never overrides the environment

### `func importLabsetFrom`

importLabsetFrom imports the labset at src (a directory, or "-" for a tar on stdin).

### `func extractTar`

extractTar unpacks a plain tar of regular files and directories into dir,
rejecting links, absolute or escaping paths, and archives over maxBytes.

### `func runBlocksPublishLabset`

runBlocksPublishLabset uploads a CI-verified labset to the private bucket
(labsets/<runtime_id>.tar.gz) so any environment can import it with
POST /api/admin/lab-authoring/labset/import. Credentials: MINIO_* from the
environment, exactly like `blocks sync`. "-" reads the labset as a tar on
stdin, like `blocks import`, so a deploy can publish from inside the backend pod.

## blocks_labset_test.go

### `func fakeArtifacts`

fakeArtifacts stands in for VerifyLocal: one passing variant whose bundles
are distinct per recipe hash.

### `func storageKey`

storageKey is the content address of b (what PutBundle would return).

### `func testInputs`

testInputs resolves the real recipe against the real block tree, with the
recipe id the recipe lab in its course bundle gives it.

### `func TestLabsetBuild_ManifestAndCache`

Second run, same cache: nothing verified, same manifest content.

Cached-only with an empty cache refuses instead of verifying.

A bundle edited after the fact fails the manifest check.

### `func TestBlocksImport_FromTarOnStdin`

End to end on a fixture: verify (faked) -> labset -> tar on stdin -> import.

### `func TestLabsetBuild_CheckerChangeReverifies`

A recipe pass belongs to the verifier that produced it: another checker id verifies again.

## blocks_verify.go

### `const debugLabImage`

debugLabImage is the local debug-lab image (resolved by scripts/lib-lab-images.sh).

### `const defaultBundlesDir`

defaultBundlesDir holds the course bundles whose recipe labs (labs/<key>/recipe.yaml)
are the platform recipes, and name their deterministic recipe ids.

### `const cacheRecipeFile`

cacheRecipeFile is a verify-cache entry's recipe (a LabsetRecipe without id).

### `var runtimeIDRe`

runtimeIDRe is what a runtime stamp must look like to name a cache entry.

### `var checkerIDRe`

checkerIDRe is what the id from scripts/checker-id.sh looks like.

### `func cacheEntryName`

cacheEntryName names the verify-cache entry of a recipe: a pass only holds for this recipe, on this lab
runtime, judged by this verifier.

### `type recipeInput`

recipeInput is one recipe file resolved against the block tree.

lab_recipes ids of the lab documents using it (labset mode)

### `func runBlocksVerify`

runBlocksVerify builds and verifies recipes against the local block tree in
local Docker (labbuild.VerifyLocal). With --artifact it writes a labset (the
platform-lab release artifact ImportLabset imports), reusing --cache entries
so an unchanged recipe on an unchanged lab runtime is never verified twice.

### `type labsetBuild`

labsetBuild assembles a labset from the verify cache, verifying (and caching)
only the recipes that are not cached yet.

block version id -> payload tar.gz

### `func writeCacheEntry`

writeCacheEntry stores a verified recipe under entry, atomically (a crashed
run never leaves a half-written entry that later runs would trust).

Entries are content-addressed: a concurrent run (or an earlier one)
already stored the same verified recipe. Keep it, drop ours.

### `var cacheEntryRe`

cacheEntryRe matches verify-cache entry names (<recipe_hash>-<runtime_id>-<checker_id>); anything else in the
cache directory, including in-flight ".tmp-" writes, is left alone.

### `func pruneCache`

pruneCache removes cache entries that no current recipe uses for runtimeID and checkerID: a cache hit never
changes an entry, so age says nothing about whether it is still needed. Only call it after a run
that covered every platform recipe (an entry for a recipe that was not in inputs would be lost).

### `func platformRecipeIDs`

platformRecipeIDs maps each recipe file (absolute path) under the course
bundles in dir to the lab_recipes id of the recipe lab next to it
(canonical.LabRecipeID of the lab's stable_key).

### `func imageRuntimeID`

imageRuntimeID reads the runtime stamp of the local image the recipes'
lab kind runs in. A labset is for exactly one runtime.

### `func gitHead`

gitHead is the checked-out commit, or "unknown" outside a git work tree.

### `func printReport`

printReport prints the failures of a report (passes were streamed by OnRun).

## main.go

### `package`

Command coursegen is the platform lab-recipe CLI: it syncs the lab-block
library and builds, verifies and imports platform recipes (`coursegen blocks`).
Course content itself ships as bundles (cmd/mf).

### `func newFlagSet`

newFlagSet returns a flag.FlagSet that reports parse errors to the caller
instead of exiting, so main can print them prefixed with the subcommand name.
