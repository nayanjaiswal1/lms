# backend/internal/project

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func (Handler) CreateProject`

CreateProject handles POST /api/projects.

### `func (Handler) GetProjects`

GetProjects handles GET /api/projects.

## models.go

### `type Project`

Project is a lightweight, personally-owned named list — not
project_requirements (an org-scoped staff marketplace board, a different
domain). Exists primarily as a task_links target_type='project' target and
a simple grouping label: no status workflow, no members.

### `type CreateRequest`

CreateRequest is the body for POST /api/projects.

## repo.go

### `func (Repo) Create`

Create inserts a new project owned by userID.

### `func (Repo) ListByUser`

ListByUser returns all of a user's projects, newest first.

## routes.go

### `type Router`

Router wires the project domain into the main chi router.

### `func New`

New builds the project Router with its full dependency graph.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts project endpoints under the caller's authenticated
group. The caller must have already applied requireAuth + requireCSRF middleware.
