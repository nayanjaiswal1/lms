package labimages

import (
	"slices"
	"strings"
)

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
	"mindforge/lab-netsec:1",
}

func Allowed(image string) bool { return slices.Contains(Platform, image) }

const tenantDeniedPrefix = "mindforge/lab-docker"

func AllowedForTenant(image string) bool {
	return Allowed(image) && !strings.HasPrefix(image, tenantDeniedPrefix)
}
