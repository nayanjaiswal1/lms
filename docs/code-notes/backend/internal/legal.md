# backend/internal/legal

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func (Handler) HandleStatus`

HandleStatus reports which legal documents the caller still needs to
(re-)accept.

### `func (Handler) HandleAccept`

HandleAccept records the caller's consent to a document's current
version. Body: {"doc_type": "..."}.

## models.go

### `package`

Package legal tracks user consent to the Terms of Service and Privacy
Policy: which version a user accepted, and when. The policy text itself is
static frontend content — this package only proves consent happened. See
backend/db/migrations/022_legal_acceptances.sql.

### `const DocTerms, DocPrivacy`

DocType values — mirrors legal_acceptances.doc_type.

### `func IsValidDocType`

IsValidDocType reports whether docType is one of the whitelisted
legal_acceptances.doc_type CHECK values.

### `func CurrentVersion`

CurrentVersion is the version string a user must have accepted for
docType. Bumping one of these forces every user to re-accept that document
on their next sign-in — there is deliberately no admin UI to edit this; a
policy change is a deploy, not a runtime toggle.

### `var AllDocTypes`

AllDocTypes lists every document a user must accept, in a stable order.

### `type Acceptance`

Acceptance is a single consent record. Matches legal_acceptances.

## repo.go

### `func (Repo) RecordAcceptance`

RecordAcceptance inserts a new consent row. Append-only — a re-acceptance
of the same doc_type/version is a new row, never an update, so the table
stays a complete audit trail.

### `func (Repo) LatestVersions`

LatestVersions returns, per doc_type, the version userID most recently
accepted — absent from the map if they never have.

## routes.go

### `type Router`

Router wires the legal-consent HTTP API.

### `func New`

New wires the legal package's repo/service/handler dependency graph.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the legal API onto the given router.
Caller has already applied RequireAuth + RequireCSRF middleware.

## service.go

### `var ErrInvalid`

ErrInvalid signals a request that failed validation before reaching the database.

### `func (Service) Status`

Status reports which documents userID still needs to (re-)accept — any
doc_type where their latest accepted version doesn't match CurrentVersion.

### `func (Service) Accept`

Accept records userID's consent to docType's current version. The version
is always the server's own CurrentVersion, never client-supplied — the
client only chooses which document it's accepting, not what "current"
means, which sidesteps the frontend ever needing to know or duplicate the
version string.
