package verify

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/mindforge/backend/internal/labs"
)

// Runtime classes: how a lab image's sandbox is isolated. A pass under one class does not carry to another.
const (
	classRunc         = "runc"
	classSysbox       = "sysbox-runc"
	classRootlessDind = "rootless-dind"
)

// Image is the resolved lab image behind a bare environment name.
type Image struct {
	ID    string // docker content id ("sha256:..."): sandboxes start from it, so a retag mid-run changes nothing
	Class string // runtime class
}

// isNested reports whether image runs a nested daemon (Docker or Kubernetes labs).
func isNested(image string) bool {
	return strings.HasPrefix(image, "mindforge/lab-docker") || strings.HasPrefix(image, "mindforge/lab-k8s")
}

// ResolveImages resolves each environment name to its image id and runtime class. pinned holds ids already known
// (the output of the `docker build` that produced the image); every other name is read from the local daemon.
func ResolveImages(ctx context.Context, names []string, pinned map[string]string) (map[string]Image, error) {
	out := make(map[string]Image, len(names))
	nestedClass := ""
	for _, name := range names {
		ref := name
		if id := pinned[name]; id != "" {
			ref = id
		}
		raw, err := exec.CommandContext(ctx, "docker", "image", "inspect", "--format", "{{.Id}}", ref).Output()
		if err != nil {
			return nil, fmt.Errorf("verify.ResolveImages: inspect image %s as %s (pull or build it first): %w", name, ref, err)
		}
		img := Image{ID: strings.TrimSpace(string(raw)), Class: classRunc}
		if isNested(name) {
			if nestedClass == "" {
				info, err := exec.CommandContext(ctx, "docker", "info", "--format", "{{json .Runtimes}}").Output()
				if err != nil {
					return nil, fmt.Errorf("verify.ResolveImages: docker info: %w", err)
				}
				nestedClass = classRootlessDind
				if strings.Contains(string(info), classSysbox) {
					nestedClass = classSysbox
				}
			}
			img.Class = nestedClass
		}
		out[name] = img
	}
	return out, nil
}

// NewDockerRuntime is the first-party verification runtime for images: sandboxes on the routed no-egress network,
// and the nested-daemon images under the same hardened profile the platform starts them with, so they boot instead
// of running as a plain container that has no dockerd. Profiles are keyed by image id because sandboxes start by id.
func NewDockerRuntime(images map[string]Image) (labs.ContainerRuntime, error) {
	nested := map[string]string{}
	sysbox := ""
	for name, img := range images {
		if isNested(name) {
			nested[img.ID] = labs.ImageProfileNestedDocker
			if img.Class == classSysbox {
				sysbox = classSysbox
			}
		}
	}
	profiles, err := labs.ResolveImageProfiles(nested, sysbox, "")
	if err != nil {
		return nil, fmt.Errorf("verify.NewDockerRuntime: image profiles: %w", err)
	}
	return labs.NewDockerContainerService(profiles).WithRoutedValidation(), nil
}
