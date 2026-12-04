# backend/internal/ciinputs

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## inputs_test.go

### `package`

Package ciinputs_test guards the lists CI uses to decide what to run again.

### `func TestBackendTestInputsCoverOutsideReads`

A backend test that reads a file outside backend/ must make CI run the backend tests when that file changes.

strings that name nothing (path-traversal cases) and files inside backend/ need no entry

### `func TestCheckerIDSources`

The checker id must move with everything that can change a lab verdict, and not with the cache migration.
