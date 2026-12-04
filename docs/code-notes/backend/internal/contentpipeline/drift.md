# backend/internal/contentpipeline/drift

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## drift.go

### `package`

Package drift is the M3 parity gate and the M8 drift check in one place:
every course tree is built, rendered through the generator and its row ids
and hashes are compared with content/baseline-ids.json.

### `const maxListed`

maxListed bounds how many differing rows an error spells out.

### `func Check`

Check builds every tree (keyed by course slug) and compares the rows its
ToCanonical -> Render path produces with the baseline rows. It returns the
number of rows compared; any course-count, id or hash difference is an error.

### `func ReadBaseline`

ReadBaseline loads a baseline-ids.json.

### `func ReadBundles`

ReadBundles reads every course folder directly under dir.

### `func CheckDir`

CheckDir is Check over the bundle folders in bundlesDir and a baseline file.

## drift_test.go

### `func TestBundlesMatchBaseline`

The committed bundles must reproduce every id and row hash of the baseline
that the legacy seed produced (M8 nightly drift check, offline).
