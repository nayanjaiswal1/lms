// Package labimages is the one list of platform lab sandbox images a tenant
// bundle may reference. It mirrors scripts/lib-lab-images.sh (the build list);
// TestPlatformMatchesBuildList fails when the two drift.
package labimages

import (
	"slices"
	"strings"
)

// Platform lists every first-party lab image as name:tag.
var Platform = []string{
	"mindforge/lab-docker:27",
	"mindforge/lab-docker-sysbox:27",
	"mindforge/lab-k8s:1.31",
	"mindforge/lab-node-web:22",
	"mindforge/lab-python-web:3.12",
	"mindforge/lab-debug:1",
	"mindforge/lab-linux:24.04",
	"mindforge/lab-iac:1",
	"mindforge/lab-obs:1",
	"mindforge/lab-cloud:1",
	"mindforge/lab-sec:1",
	"mindforge/lab-docker-static:1",
	"mindforge/lab-ci:1",
	"mindforge/lab-sre:1",
}

// Allowed reports whether image is a platform image. First-party bundles may
// use any of them.
// ponytail: images are pinned by tag, not digest; digest pinning is deferred to M10.
func Allowed(image string) bool { return slices.Contains(Platform, image) }

// tenantDeniedPrefix marks the nested-docker images (dind, sysbox, rootless):
// they need elevated capabilities, so a tenant bundle never runs them.
const tenantDeniedPrefix = "mindforge/lab-docker"

// AllowedForTenant reports whether a tenant bundle may run image: a platform
// image that is not privileged/nested-docker.
func AllowedForTenant(image string) bool {
	return Allowed(image) && !strings.HasPrefix(image, tenantDeniedPrefix)
}
