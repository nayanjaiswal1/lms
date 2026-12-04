package verify

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/mindforge/backend/internal/labs"
)

const (
	classRunc         = "runc"
	classSysbox       = "sysbox-runc"
	classRootlessDind = "rootless-dind"
)

type Image struct {
	ID    string
	Class string
}

func isNested(image string) bool {
	return strings.HasPrefix(image, "mindforge/lab-docker") || strings.HasPrefix(image, "mindforge/lab-k8s")
}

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
