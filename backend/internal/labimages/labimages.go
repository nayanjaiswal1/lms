// Package labimages is the one list of platform lab sandbox images a tenant
// bundle may reference. It mirrors scripts/lib-lab-images.sh (the build list);
// TestPlatformMatchesBuildList fails when the two drift.
package labimages

import "slices"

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

// Allowed reports whether image is a platform image. Tenant bundles may use
// only these; first-party bundles are not checked (digests pin them at M10).
func Allowed(image string) bool { return slices.Contains(Platform, image) }
