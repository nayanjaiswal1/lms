package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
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
	rt := labs.NewDockerContainerService(nil)
	res, err := verify.VerifyBundle(ctx, rt, b, tree, verify.Options{
		Cache: &verify.MemCache{}, RuntimeID: runtimeID,
		OnLab: func(l verify.LabResult) { fmt.Printf("%-40s %s\n", l.Key, labStatus(l)) },
	})
	if err != nil {
		return err
	}
	for _, l := range res.Labs {
		for _, f := range l.Failures {
			fmt.Printf("  %s: %s\n", l.Key, f)
		}
	}
	if *out != "" {
		raw, err := json.MarshalIndent(res, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(*out, append(raw, '\n'), 0o644); err != nil {
			return fmt.Errorf("write --out: %w", err)
		}
	}
	if !res.Passed() {
		return fmt.Errorf("bundle %s failed verification", b.Digest)
	}
	fmt.Printf("%s verified (%d lab(s), %d skipped)\n", b.Digest, len(res.Labs), len(res.Skipped()))
	return nil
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
		return "no-images", nil
	}
	return strings.Join(ids, "."), nil
}
