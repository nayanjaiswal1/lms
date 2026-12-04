# backend/internal/platformoverview

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## overview.go

### `package`

Package platformoverview serves the /platform home page: one read-only
rollup of what is waiting for platform staff and how the platform is doing.

### `type Queues`

Queues counts the items waiting for a staff decision, across every org.

### `type Growth`

Growth is signups and active users over the trailing 7 and 30 days.

### `type Ops`

Ops is the owner-only operations health block (jobs and backups are owner pages).

### `type Overview`

Overview is the GET /api/admin/platform/overview payload. Ops is null for
platform staff who are not the owner.

### `func Load`

Load reads the rollup; includeOps adds the owner-only block.

### `type Router`

Router serves the overview endpoint.

### `func (Router) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the endpoint for platform staff; the ops block
is included only for the owner. Caller must already be inside an authenticated group.

## overview_db_test.go

### `func TestLoadCountsOpenWorkAndGatesOps`

Load counts only open work and recent users, and the ops block (jobs,
backups) exists only when asked for, so staff who are not the owner never get it.
