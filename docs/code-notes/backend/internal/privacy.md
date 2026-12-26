# backend/internal/privacy

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## consent_http.go

### `func EnforceAIConsent`

EnforceAIConsent writes a 403 carrying deniedMessage, or a 500 when consent
cannot be read, and returns false unless userID has opted in to AI processing.

## erasure_db_test.go

### `func TestErasure_RemovesPersonalContentKeepsRetained`

Erasure must remove personal content (diary, captures + blobs, MCP action
log), keep the retained records, and the export must list the same content.

### `func TestReErase_ReplaysErasureAfterRestore`

A restore resurrects accounts erased after the snapshot; ReErase must erase them
again, skip accounts already erased or absent from the restored DB, and
ErasedUserIDs must list them for the next restore.

## handler.go

### `type stepUpRequest`

stepUpRequest is the re-verification body shared by export and deletion.

### `func (Handler) verified`

verified decodes the step-up body and re-verifies the caller.

### `func (Handler) HandleExport`

HandleExport returns the caller's full exportable data bundle as a JSON
download. Body: stepUpRequest.

### `func (Handler) HandleDeleteAccount`

HandleDeleteAccount anonymizes the caller's account and ends every
session. Body: stepUpRequest.

### `func (Handler) HandleGetSettings`

HandleGetSettings returns the caller's AI consent and nominee.

### `func (Handler) HandleSetAIConsent`

HandleSetAIConsent records or withdraws consent. Body: {"consent": bool}.

### `func (Handler) HandleSetNominee`

HandleSetNominee stores or clears the nominee. Body: {"nominee": {...}|null}.

## repo.go

### `package`

Package privacy implements the data-subject rights a user can exercise on
their own account: exporting a copy of their personal data, and deleting
(anonymizing) their account. See docs/auth.md for the users.status
mechanism this reuses to kill sessions and block sign-in.

### `type exportQuery`

exportQuery is one section of the export bundle: a label and the query
that produces it, scoped to userID via $1.

### `var exportQueries`

exportQueries is the MVP scope of an account's exportable data — additive
by design, more tables can be appended here without touching the API
contract (see plan doc). Each query is scoped to the caller's own userID
only, never joins across other users' data.

Project Workspace (internal/workspace), Phase 1 — additive per
docs/project-workspace-plan/02-auth-security.md §4.7.

### `var exportSkippedTables`

exportSkippedTables are user-FK tables left out of the generic export
sweep: either already covered by a curated section in exportQueries, or
holding credentials/secret material (token hashes, key material) that is
not the user's personal data to download and would be dangerous to leak.

### `func (Repo) ExportData`

ExportData gathers every section of userID's exportable data into a single
map, keyed by section name. A missing/empty section is an empty slice, not
an error — most users have no course purchases, for instance. The curated
sections in exportQueries come first; every other user-owned table (diary,
journal, captures, habits, notes, calendar, SRS, AI interactions, labs...)
is then swept from the live catalog, keyed by table name, so a table added
later is exported without touching this package.

### `const DeletionReason`

DeletionReason is stored in users.status_reason: operator-facing context for
why the account is deactivated.

### `var retainedUserTables`

retainedUserTables are tables with an ON DELETE CASCADE foreign key to
users that erasure deliberately keeps: the rows are anonymized in effect
because the users row they point at is scrubbed. Each is held for a reason
other than the data subject's own convenience: tax/financial records,
proof of consent, or records the org (not the user) controls and that other
people's records depend on. Every other cascade child is deleted. A new
table with a user FK is therefore erased by default; it must be listed here
(with a reason) to be kept.

financial / tax records

proof of consent

records controlled by the org or shared with other people

### `type querier`

querier is satisfied by both *pgxpool.Pool and pgx.Tx.

### `func userCascadeTables`

userCascadeTables lists every (table, column) whose single-column foreign
key to users(id) is ON DELETE CASCADE, read from the live catalog so a
table added by a later migration is erased without touching this package.

### `func (Repo) AnonymizeAndDeletePII`

AnonymizeAndDeletePII erases userID's personal data in one transaction:
every cascade child of users except retainedUserTables is deleted, MCP
action logs (full tool args and before/after text) are deleted, the users
row is anonymized (never hard-deleted: content it authored sits under
ON DELETE RESTRICT elsewhere, e.g. assessments.created_by), and the stored
capture blobs are removed from object storage before the commit, so a
storage failure rolls everything back and the request can be retried.
The same transaction deactivates the account and revokes its sessions, so a
failure can never leave an anonymised but still-active account.

Read the pre-anonymize email first: project_interests are keyed by the
applicant's own submitted email (citext), not by user_id, for
anonymous public-form submissions later linked to an account.

Before the UPDATE below: changing the email locks the user row against the
reference a refresh's new token needs, so an in-flight refresh must finish first.

### `func (Repo) ErasedUserIDs`

ErasedUserIDs lists every account erased through AnonymizeAndDeletePII. The
backup scripts keep this list outside the database so a restore can replay
erasures that happened after the restored snapshot (docs/backup-dr.md).

### `func (Repo) ReErase`

ReErase erases each of userIDs that exists in this database and is not
already erased; ids absent from the database (created after the restored
snapshot) are skipped. Every id is attempted; the first failure is returned.
It returns how many accounts were erased.

### `func avatarBlobKey`

captureBlobKeys returns the object-storage keys of userID's uploaded
captures, read before the capture rows are deleted.
avatarBlobKey is the storage key of an avatar this user uploaded
(avatars/<user>/<file>), or "" for none or an external (OAuth) picture.

## routes.go

### `type Router`

Router wires the privacy (data export/deletion) HTTP API.

### `func New`

New wires the privacy package's repo/service/handler dependency graph.
cache is flushed after account deletion so the dead session is rejected at
once; stepUp re-verifies the caller before export and deletion.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the privacy API onto the given router.
Caller has already applied RequireAuth + RequireCSRF middleware.

## service.go

### `func (Service) Export`

Export returns the caller's full exportable data bundle.

### `func (Service) DeleteAccount`

DeleteAccount anonymizes userID's personal data, deactivates the account and
kills every session in one transaction, then drops the cached session
version so live access tokens are refused immediately. The handler has
already re-verified the caller (auth.StepUp).

## settings.go

### `var ErrAIConsentRequired`

ErrAIConsentRequired is returned by AI-backed features that send a user's
own content to a third-party model provider when the user has not opted in.

### `var ErrInvalidNominee`

ErrInvalidNominee signals a nominee payload that failed validation.

### `type Nominee`

Nominee is the person a user designates to exercise their data rights
(DPDP s.14).

### `type Settings`

Settings is the caller's privacy configuration.

### `type rowQuerier`

rowQuerier is satisfied by *pgxpool.Pool and pgx.Tx.

### `func HasAIConsent`

HasAIConsent reports whether userID has opted in to AI processing of their
content. Shared by every AI path that sends user text to a provider.

### `func RequireAIConsent`

RequireAIConsent returns ErrAIConsentRequired unless userID has opted in.

### `func (Repo) GetSettings`

GetSettings returns userID's privacy settings; a user with no row has
everything off/unset.

### `func (Repo) SetAIConsent`

SetAIConsent records or withdraws userID's AI processing consent.

### `func (Repo) SetNominee`

SetNominee stores userID's nominee; nil clears it.

### `func normalizeNominee`

normalizeNominee trims and validates a nominee payload. A nil or fully
blank payload means "clear the nominee".

## repo.go

### retained tables

earnings and payouts are financial records and stay after account erasure. session_attendance, homework_submissions and peer_reviews belong to the group's record; the author is anonymised with the user row.

### lab recordings and attachments

`lab_recordings` and `lab_attachments` cascade from `users`, so the export lists their rows and erasure removes them without a list here. The export holds the recording's details (when, length, size), not the terminal output: the learner replays that in the app. The stored object goes through `lab_recording_tombstones`, filled by the delete trigger, so erasure does not depend on object storage being up.
