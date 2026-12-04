# backend/internal/labimages

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## labimages.go

### `package`

Package labimages is the one list of platform lab sandbox images a tenant
bundle may reference. It mirrors scripts/lib-lab-images.sh (the build list);
TestPlatformMatchesBuildList fails when the two drift.

### `var Platform`

Platform lists every first-party lab image as name:tag.

### `func Allowed`

Allowed reports whether image is a platform image. First-party bundles may
use any of them.
ponytail: images are pinned by tag, not digest; digest pinning is deferred to M10.

### `const tenantDeniedPrefix`

tenantDeniedPrefix marks the nested-docker images (dind, sysbox, rootless):
they need elevated capabilities, so a tenant bundle never runs them.

### `func AllowedForTenant`

AllowedForTenant reports whether a tenant bundle may run image: a platform
image that is not privileged/nested-docker.
