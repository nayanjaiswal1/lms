# backend/internal/storage

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## bundle.go

### `const BundleKeyPrefix`

BundleKeyPrefix is the private-store prefix every lab bundle (scenario
workspace/grader bundles and authoring block payloads) lives under.

### `func BundleKey`

BundleKey is the content-addressed private-store key for a bundle.

### `func PutBundle`

PutBundle uploads data to store under its content-addressed key and returns
(key, sha256). Immutable and idempotent: identical bytes always land on the
same key. Callers must call this BEFORE committing the DB row that
references the key. Shared by labs.Service.StoreBundle and the lab-authoring
block sync so both write the exact same key scheme.

## minio.go

### `func NewMinioClient`

A presigned URL's signature is bound to the host it was signed against.
`client` talks to MinioEndpoint (the internal Docker-network hostname,
e.g. "minio:9000"), which browsers can't resolve. Presigned URLs handed
to the browser must instead be signed against MinioPublicEndpoint.

### `const presignedPostTTL`

presignedPostTTL bounds how long an upload policy stays valid.

### `type PrivateMinioClient`

PrivateMinioClient implements storage.PrivateStore against its own bucket
(cfg.MinioPrivateBucket) that EnsureBucket below never grants a public-read
policy to — unlike MinioClient.EnsureBucket above, whose whole point is to
make its bucket world-readable for browser-served assets (avatars, etc.).
It shares the same internal (non-public) minio client host/credentials as
MinioClient — nothing reachable through this type is ever signed for or
served to a browser, so there is no "public client" half to duplicate.

### `func NewPrivateMinioClient`

NewPrivateMinioClient builds a PrivateMinioClient against cfg.MinioPrivateBucket.

### `func (PrivateMinioClient) EnsureBucket`

EnsureBucket creates the private bucket if missing. Critically, unlike
MinioClient.EnsureBucket, this NEVER calls SetBucketPolicy — a MinIO/S3
bucket defaults to fully private (no anonymous access of any kind) until a
policy explicitly grants it, and granting one here would defeat the entire
point of this type existing.

## noop.go

### `type NoopPrivateClient`

NoopPrivateClient implements PrivateStore when MinIO isn't configured
(MinioAccessKey empty — see config.Config's doc comment). Lab-kind builds
simply cannot upload/grade bundles in that deploy, same degrade-gracefully
policy every other storage-backed feature already follows.

## storage.go

### `type StorageClient`

StorageClient is the provider-agnostic interface for object storage.

Upload stores the content of r under key and returns its public URL.

Download reads back the full object stored at key — used server-side
(e.g. the captures pipeline reading an uploaded image/PDF for AI
processing) where a redirect-to-browser presigned URL doesn't apply.

Delete removes key. Returns nil if the key does not exist.

PresignedPost returns a time-limited POST-policy upload target: the
client must submit the returned form fields plus a "file" part to url.
The policy pins the key, the exact content type and a 1..maxBytes size
range, which a presigned PUT cannot enforce.

PresignedGetURL returns a time-limited URL for a client to GET an object.

### `var ErrStorageUnavailable`

ErrStorageUnavailable is returned by NoopClient presigned methods.

### `type PrivateStore`

PrivateStore is a narrower interface than StorageClient for objects that
must never be reachable by a public bucket policy or a presigned URL — the
lab-kind bundle store (docs/debug-labs.md §B5): grader bundles contain
hidden tests and reference fixes, and workspace bundles are only ever
streamed server-side into a container, never fetched by a browser.
Deliberately has no presigned-URL methods: the only way data moves through
this interface is a server-side Upload/Download/Delete call.

Upload stores r under key (idempotent — callers use a content-addressed
key, e.g. "lab-bundles/<sha256>.tar.gz", so re-uploading identical
content is a safe no-op overwrite of the same bytes).

Download reads back the full object stored at key.

Delete removes key. Returns nil if the key does not exist.

List returns every object whose key starts with prefix — used only by
the orphan-GC job.
