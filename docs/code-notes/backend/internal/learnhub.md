# backend/internal/learnhub

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `type Handler`

Handler exposes the Learn hub aggregator over HTTP.

### `func New`

New constructs the Learn hub aggregator handler from a connection pool.

### `func (Handler) GetStats`

GetStats handles GET /api/learn/hub-stats — the single count-per-card
payload backing the Learn hub page, replacing 9 separate full-list
fetches across 9 domains with one query.

## models.go

### `type Stats`

Stats is the payload for GET /api/learn/hub-stats — one cheap count per
Learn hub card, computed with COUNT(*)/SUM() queries instead of the
per-domain full-list fetches the hub page used to make.

## repo.go

### `func NewRepo`

NewRepo constructs a Repo over the shared connection pool.

### `const statsQuery`

statsQuery computes every Learn hub card's count in a single round trip.
Each subquery mirrors the WHERE-clause scoping of the domain's own
existing list endpoint (see the comment above each block) so the numbers
shown here always agree with what that endpoint would return — this
query only replaces "fetch every row" with "count the rows", it does not
change which rows count.

  - enrollments: courses.Repo.GetMyEnrollments's WHERE (user + course org, not archived)
  - roadmap: the user's generated paths (goal_description set, not deleted), then picks the same
    roadmap the frontend used to pick via `find(status==='active') ??
    roadmaps[0]` out of a DESC-by-created_at list — ORDER BY
    (status='active') DESC, created_at DESC LIMIT 1 is exactly that.
  - prep plans: interviewprep.Repo.ListPlans's WHERE (user only)
  - pending assessments: assessment.Repo.ListAssignedForUser's WHERE,
    plus the same "fully spent and passed" exclusion the frontend applied
    client-side (attempts_used >= max_attempts && best_passed)
  - highlights: highlights.Repo.ListByUser's WHERE with savedOnly=true
    (the hub always calls getMyHighlights(true))
  - due cards: srs.Repo.GetDueCards's WHERE, as a COUNT instead of a list
  - paths: paths.Repo.ListUserPaths's WHERE/JOINs, summed across paths
  - wiki spaces: wiki.Repo.ListSpaces's WHERE (org only)
  - interview-exp posts: interviewexp.Repo.ListPosts's WHERE with no
    filters applied (the hub always calls listPosts({}))

### `func (Repo) GetStats`

GetStats computes every Learn hub card's count for userID/orgID in one
query — see statsQuery's doc comment for how each subquery maps back to
the domain endpoint it replaces.

## routes.go

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the Learn hub aggregator endpoint.
