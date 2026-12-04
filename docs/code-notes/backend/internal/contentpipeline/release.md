# backend/internal/contentpipeline/release

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## build_test.go

### `func TestBuildRejectsBadBundles`

A lab naming a recipe that is not in the bundle must error, not
reach the renderer with a nil RecipeSpec.

### `func TestBuildRejectsNonCanonicalAndBadKeys`

A comment never reaches SQL but would change the digest.

## read.go

### `func ReadArchive`

ReadArchive unpacks a bundle tar.gz produced by Build into its folder tree.
The archive is untrusted: only regular files are accepted, sizes are bounded
while reading (a gzip bomb never expands past the tree caps), every file is
checked against manifest.json's sha256/size, no file may be missing from or
absent in the manifest, and the tree passes bundle.CheckTree.

read-only stream; nothing to flush

## read_test.go

### `func TestReadArchive`

zeros compress to almost nothing

"" = must succeed

## release.go

### `package`

Package release builds the immutable, content-addressed artifact of one
course folder: a manifest (every file with sha256 + size, entity summary),
a bundle digest over the canonical manifest bytes, and a deterministic
tar.gz archive. Same folder => identical digest and archive bytes.

The digest is the sha256 of the canonical manifest bytes, NOT of the tgz:
tar/gzip output is deterministic for one toolchain but its bytes are not
content-addressed. A consumer verifies a received archive by unpacking it and
checking every file's sha256/size against the manifest, and the manifest
bytes against the digest.

### `const SchemaVersion`

SchemaVersion is the manifest/bundle layout version.

### `type File`

File is one manifest file entry.

### `type Entity`

Entity is one stable-key entity of the course with the id the generator
emits for it (same canonical.ID derivation). Kinds: course, section, module,
lab, task, question. A task's stable_key is "<lab key>#<task key>", a
question's "<quiz key>#<question key>"; a section's is "<course>/<section>".

### `type LabBlock`

LabBlock is a platform lab block version pinned by a recipe.

"key@version"

canonical.LabBlockVersionID

### `type Lab`

Lab is the runtime a lab declares. Image is the lab.yaml environment, a
tag; ImageDigest stays empty until a digest is recorded in the model (none
is today, see Manifest.UnpinnedImages).

lab_type

### `type Manifest`

Manifest describes a bundle. Its canonical JSON bytes define the digest.

IDNamespace is empty in a built bundle (first-party ids). The ingest
service records the tenant namespace it rendered with in the stored copy.

UnpinnedImages lists lab images referenced by tag only: the model holds
no digest, so none is invented.

### `type Bundle`

Bundle is the result of Build.

canonical JSON the digest is computed over

"sha256:<hex>"

deterministic tar.gz

### `func Build`

Build validates the folder (it must convert to the canonical model and
render through the generator) and packs it. Any validation error fails the build.

Canonical-form check: fields that never reach SQL (solution_script,
source, ordering, comments) would otherwise change the digest without
changing the rendered rows. Re-serialising the parsed model must give
back exactly the submitted bytes.

### `var localeRe`

localeRe mirrors module_translations_locale_check.

### `func archive`

archive packs manifest.json first, then files in sorted order, with zeroed
metadata and a fixed gzip header.

zero ModTime, no name

### `func (Manifest) WithNamespace`

WithNamespace returns a copy of m recording ns, with every entity id
re-derived under it (same derivation as manifestFor and the generator).
