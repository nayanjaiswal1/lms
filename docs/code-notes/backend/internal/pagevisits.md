# backend/internal/pagevisits

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func (Handler) Record`

Record handles POST /api/me/page-visits

### `func (Handler) List`

List handles GET /api/me/page-visits

### `type Router`

Router wires the pagevisits domain into the main chi router.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the endpoints under the caller's authenticated group (requireAuth + requireCSRF already applied).

## models.go

### `var pathPattern`

A nav destination: absolute, no query or fragment.

### `type Visit`

Visit is how many times one page was opened since the client last reported.

### `type Lists`

Lists is what the finder shows: pages by last visit, and pages by visit count.

### `func (RecordRequest) Validate`

Validate checks a batch at the boundary, before any DB call.

## repo.go

### `func (Repo) Record`

Record adds the counts and trims the user's rows to the most recent keepPerUser, in one transaction.

### `func (Repo) Lists`

Lists returns the user's pages by last visit and by visit count (constant ORDER BY clauses, never user input).
