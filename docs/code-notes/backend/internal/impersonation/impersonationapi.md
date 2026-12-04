# backend/internal/impersonation/impersonationapi

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## routes.go

### `package`

Package impersonationapi mounts the HTTP endpoints of the read-only "view as
user" feature. It lives apart from package impersonation because the auth
middleware imports that store, and these routes import the middleware.

### `type Router`

Router mounts the view-as endpoints.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the endpoints. Caller must already be inside an
authenticated group (RequireAuth + RequireCSRF).

### `func (Router) end`

end closes the caller's session named by the cookie and always clears it, so
a stale or already-ended cookie never leaves the browser stuck in the view.

### `func (Router) history`

history lists past views of the caller's own account.
