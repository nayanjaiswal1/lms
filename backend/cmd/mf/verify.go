package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/verify"
	"github.com/mindforge/backend/internal/labs"
)

func runVerify(args []string) error {
	fs := newFlagSet("verify")
	in := fs.String("in", "", "bundle .tgz or course folder (required)")
	out := fs.String("out", "", "write the result as JSON here (the attestation `mf publish --verify-result` reads)")
	runtime := fs.String("runtime", "docker", "sandbox runtime (only docker)")
	cacheDir := fs.String("cache", "", "directory of passed results keyed by bundle digest + runtime (whole bundle) and by lab content + runtime (each passed lab); a hit skips the run")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *in == "" {
		return errors.New("--in is required")
	}
	if *runtime != "docker" {
		return fmt.Errorf("unknown --runtime %q (only docker)", *runtime)
	}
	b, tree, err := verify.Load(*in)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	images := map[string]bool{}
	for _, l := range b.Manifest.Labs {
		if l.Image != "" {
			images[l.Image] = true
		}
	}
	runtimeID, err := dockerRuntimeID(ctx, images)
	if err != nil {
		return err
	}
	// A passed result for this exact bundle on this exact runtime is final: both are content-addressed.
	var cached string
	if *cacheDir != "" {
		cached = filepath.Join(*cacheDir, strings.ReplaceAll(b.Digest, ":", "-")+"."+runtimeID+".json")
		if raw, err := os.ReadFile(cached); err == nil {
			fmt.Printf("%s verified earlier on this runtime (cache hit)\n", b.Digest)
			return writeResult(*out, raw)
		}
	}
	profiles, err := nestedProfiles(ctx, images)
	if err != nil {
		return err
	}
	rt := labs.NewDockerContainerService(profiles).WithRoutedValidation()
	opts := verify.Options{
		Cache: &verify.MemCache{}, RuntimeID: runtimeID,
		OnLab: func(l verify.LabResult) { fmt.Printf("%-40s %s\n", l.Key, labStatus(l)) },
	}
	if *cacheDir != "" {
		opts.LabCache = verify.DirCache{Dir: *cacheDir} // a changed bundle re-runs only its changed labs
	}
	res, err := verify.VerifyBundle(ctx, rt, b, tree, opts)
	if err != nil {
		return err
	}
	for _, l := range res.Labs {
		for _, f := range l.Failures {
			fmt.Printf("  %s: %s\n", l.Key, f)
		}
	}
	raw, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if err := writeResult(*out, raw); err != nil {
		return err
	}
	if !res.Passed() {
		return fmt.Errorf("bundle %s failed verification", b.Digest)
	}
	if cached != "" {
		if err := os.MkdirAll(*cacheDir, 0o755); err != nil {
			return fmt.Errorf("--cache: %w", err)
		}
		if err := writeResult(cached, raw); err != nil {
			return err
		}
	}
	fmt.Printf("%s verified (%d lab(s), %d skipped)\n", b.Digest, len(res.Labs), len(res.Skipped()))
	return nil
}

// writeResult saves a verify result; an empty path means the caller did not ask for one.
func writeResult(path string, raw []byte) error {
	if path == "" {
		return nil
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return fmt.Errorf("write result %s: %w", path, err)
	}
	return nil
}

// nestedProfiles gives the nested-Docker images the same hardened profile the platform starts them with (sysbox-runc
// when the host has it), so their sandboxes boot instead of running as a plain container that has no dockerd.
func nestedProfiles(ctx context.Context, images map[string]bool) (map[string]labs.ImageProfile, error) {
	names := map[string]string{}
	for img := range images {
		if strings.HasPrefix(img, "mindforge/lab-docker") || strings.HasPrefix(img, "mindforge/lab-k8s") {
			names[img] = labs.ImageProfileNestedDocker
		}
	}
	if len(names) == 0 {
		return nil, nil
	}
	out, err := exec.CommandContext(ctx, "docker", "info", "--format", "{{json .Runtimes}}").Output()
	if err != nil {
		return nil, fmt.Errorf("docker info: %w", err)
	}
	runtime := ""
	if strings.Contains(string(out), "sysbox-runc") {
		runtime = "sysbox-runc"
	}
	profiles, err := labs.ResolveImageProfiles(names, runtime, "")
	if err != nil {
		return nil, fmt.Errorf("image profiles: %w", err)
	}
	return profiles, nil
}

func labStatus(l verify.LabResult) string {
	switch {
	case l.Skipped != "":
		return "SKIP " + l.Skipped
	case len(l.Failures) > 0:
		return "FAIL"
	}
	return "PASS"
}

// dockerRuntimeID names the lab runtime: the content ids of the local images
// the bundle's labs run in (a pulled/rebuilt image gets a new id).
func dockerRuntimeID(ctx context.Context, images map[string]bool) (string, error) {
	names := make([]string, 0, len(images))
	for img := range images {
		names = append(names, img)
	}
	sort.Strings(names)
	ids := make([]string, 0, len(names))
	for _, img := range names {
		out, err := exec.CommandContext(ctx, "docker", "image", "inspect", "--format", "{{.Id}}", img).Output()
		if err != nil {
			return "", fmt.Errorf("inspect image %s (pull or build it first): %w", img, err)
		}
		ids = append(ids, strings.TrimPrefix(strings.TrimSpace(string(out)), "sha256:")[:12])
	}
	if len(ids) == 0 {
		return "routed-no-images", nil
	}
	return "routed-" + strings.Join(ids, "."), nil // sandboxes validate on the routed no-egress network
}
