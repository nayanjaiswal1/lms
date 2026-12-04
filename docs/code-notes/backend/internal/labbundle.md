# backend/internal/labbundle

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## labbundle.go

### `const KeyPrefix`

The private-store prefix every lab bundle (scenario workspace and grader bundles, authoring block payloads)
lives under.

### `func Put`

Uploads to the content-addressed key and returns (key, sha256). Identical bytes always land on the same key, so
it is idempotent. Call it before committing the DB row that references the key. `labs.Service.StoreBundle` and
the lab-authoring block sync both use it, so they write the same key scheme.
