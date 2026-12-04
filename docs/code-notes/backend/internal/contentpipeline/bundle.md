# backend/internal/contentpipeline/bundle

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## bundle.go

### `package`

Package bundle is the readable folder format for a course and a lossless
converter between it and the canonical model (canonical -> folder ->
canonical is deep-equal; `mf build` feeds the second direction to the
generator so ids and content hashes are unchanged).

Layout, relative to one course folder:

	course.yaml                          course metadata
	modules/NN-<section>/PP-<key>.md     lesson: yaml frontmatter + markdown body
	modules/NN-<section>/PP-<key>.quiz.yaml
	labs/<key>/lab.yaml                  small: ids, flags, task list, hints
	labs/<key>/setup.sh                  setup_script
	labs/<key>/files/<path>              starter files, order kept in lab.yaml
	labs/<key>/tasks/<task>.md           task description
	labs/<key>/grader/<task>.sh          verification_script
	labs/<key>/solution/<task>.sh        solution_script (never shipped)
	labs/<key>/recipe.yaml               recipe spec of a recipe lab
	i18n/<lang>/<lesson stable_key>.md   translated lesson body, opaque markdown

Every entity keeps its original id_key as stable_key, so ids are never
regenerated. A lab attached to a lesson lives in labs/<lesson key>/ and
names that lesson in lab.yaml (lesson: <stable_key>). <key> is the id_key
with characters outside [A-Za-z0-9._-] replaced by '-'; Output is
deterministic (field order, sorted map keys, fixed indent).

Translations are carried verbatim (Course.I18n, keyed
"<lang>/<lesson stable_key>.md"; release.Build requires the key to name an
existing lesson).
Not represented: Document.Path (a source-file detail, empty after
ToCanonical).

### `const SchemaVersion`

SchemaVersion is the course.yaml layout version this package reads and writes.

### `type Tree`

Tree is a folder as path -> file bytes, slash-separated, relative to the course folder.

### `type Course`

Course is the canonical model of one course folder.

I18n holds translation files as "<lang>/<lesson stable_key>.md" -> bytes; nil when none.

### `const RecipeMarker`

RecipeMarker is the canonical LabSpec.Recipe value of a bundle lab: the
recipe file is always the sibling recipe.yaml.

### `func FromCanonical`

FromCanonical writes the course as a folder tree.

### `var quizOpts`

Quiz zero scalars are kept: starter_code is a free-form map where an
empty-string value is meaningful. Options is the one list authors write as
an explicit `options: []` (subjective questions), which must stay distinct
from absent.

### `func encodeRecipe`

encodeRecipe keeps params verbatim (free-form), omitting only a nil map,
which would otherwise read back as an empty one.

### `type labYAML`

labYAML is lab.yaml: a standalone lab (Common set) or a lesson's lab
(Lesson set, Common empty and therefore omitted).

### `func (Tree) putLab`

The recipe lives in recipe.yaml; its presence replaces lab.yaml's
`recipe:` path (a source-file detail), which readLab rederives.

### `func ToCanonical`

ToCanonical parses a folder tree back into the canonical model. Documents
are ordered by (section position, position, id_key). The tree is checked
with CheckTree first and every file must be consumed: an unrecognized file
is an error, never silently ignored.

## bundle_test.go

### `func TestBundlesAreCanonicalAndLossless`

Every committed bundle must be in canonical form: reading it into the
canonical model and writing it back reproduces the same files, so a
hand-edited bundle that the tooling would rewrite differently is caught.

## check.go

### `const MaxTreeBytes, MaxTreeFiles, MaxFileBytes, ...`

Caps on one course folder. The largest real course is ~4 MB over 224 files
(largest file ~100 KB); these leave generous headroom while bounding what an
untrusted zip can make the readers allocate.

reservedManifest is written by release.Build at the archive root.

### `func ValidSlug`

ValidSlug reports whether s is a safe course slug (it names output files).

### `func isStarterFile`

isStarterFile reports whether p is labs/<key>/files/<path>.

### `func CheckTree`

CheckTree is the trust boundary for a Tree from an untrusted source: every
key must be a clean relative slash path (no traversal, backslash, NUL or
dot-prefixed segment, not the reserved top-level manifest.json) and the tree
must fit the size caps. It reports up to maxReported problems.

Lab starter files are workdir content (real labs ship .lab/start.sh);
they are never materialised on the host, so dot segments are allowed.

## check_test.go

### `func TestCheckTreeRejects`

Dot segments are legitimate inside lab starter files.

## dir.go

### `func ReadDir`

ReadDir reads every regular file under root into a Tree. Symlinks and other
special files are rejected (lstat semantics, never followed), and the size
caps are enforced before a file is read.

### `func Diff`

Diff lists every difference between two courses (nil when deep-equal).
Documents are matched by id_key, so order is irrelevant.

## yamlio.go

### `const canonicalKey, bundleKey`

Canonical field name -> bundle field name. Every entity keeps its original
id_key, spelled stable_key on disk.

### `type opts`

opts controls how much of a zero value is left out of the written yaml.
Absent keys decode to zero values, so omission is lossless except for
pointers and free-form maps, which callers keep by choosing narrow opts.

also drop zero scalars (0, false, "")

prune nested mappings, not just the top-level one

free-form document: do not rename id_key

keep names a key whose empty values are never pruned, so an explicit
`key: []` survives. Caveat: nil and empty both encode as `[]` here, so
callers that must tell absent from empty (see encodeQuiz, encodeRecipe)
drop the key themselves in pre when the Go value is nil.

runs on the encoded node before pruning

### `func encode`

encode renders v as deterministic yaml: struct field order, sorted map
keys, 2-space indent. Null and empty collections at the top level are
always omitted.

### `func decode`

decode strictly parses yaml written by encode into v; unknown keys fail.

empty document: leave v at its zero value
