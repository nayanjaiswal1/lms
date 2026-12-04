# backend/internal/sitestatus

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `package`

Package sitestatus serves the site-wide banner and read-only maintenance
switch: a public read for every page, and owner-only writes from /platform.

### `func (Router) RegisterPublicRoutes`

RegisterPublicRoutes mounts the anonymous read every page uses.

### `func (Router) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the owner's editor. Caller must already be
inside an authenticated group.

### `type publicBanner`

Version changes whenever the banner is saved; dismissals are keyed by it.

### `func (Router) getAdmin`

getAdmin returns the banner as saved, including one outside its window, so
the editor shows what is scheduled.
