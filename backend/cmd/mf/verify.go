package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"regexp"
	"time"

	"github.com/mindforge/backend/internal/contentpipeline/verify"
)

func runVerify(args []string) error {
	fs := newFlagSet("verify")
	in := fs.String("in", "", "bundle .tgz or course folder (required)")
	out := fs.String("out", "", "write the result as JSON here (the attestation `mf publish --verify-result` reads)")
	runtime := fs.String("runtime", "docker", "sandbox runtime (only docker)")
	cacheDir := fs.String("cache", "", "directory of passed labs keyed by lab content, image id, runtime class and checker id; a hit skips that lab (needs --checker-id)")
	checker := fs.String("checker-id", "", "id of the verifier's source (scripts/checker-id.sh); required with --cache")
	imageIDs := fs.String("image-ids", "", "file of \"<image> <id>\" lines naming the exact images to verify on (default: what each name resolves to now)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *in == "" {
		return errors.New("--in is required")
	}
	if *runtime != "docker" {
		return fmt.Errorf("unknown --runtime %q (only docker)", *runtime)
	}
	if *cacheDir != "" && !checkerIDRe.MatchString(*checker) {
		return errors.New("--cache needs --checker-id \"$(bash scripts/checker-id.sh)\" (16-64 hex characters)")
	}
	var pinned map[string]string
	if *imageIDs != "" {
		var err error
		if pinned, err = readImageIDs(*imageIDs); err != nil {
			return err
		}
	}
	b, tree, err := verify.Load(*in)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	images, err := verify.ResolveImages(ctx, manifestImages(b.Manifest), pinned)
	if err != nil {
		return err
	}
	rt, err := verify.NewDockerRuntime(images)
	if err != nil {
		return err
	}
	opts := verify.Options{
		Images: images, CheckerID: *checker,
		OnLab: func(l verify.LabResult) { fmt.Printf("%-40s %s\n", l.Key, labStatus(l)) },
	}
	if *cacheDir != "" {
		opts.LabCache = &verify.DirCache{Dir: *cacheDir} // a changed bundle or image re-runs only the labs it touches
		n, err := migrateLegacyCache(*opts.LabCache, b, tree, images, *checker)
		if err != nil {
			return err
		}
		if n > 0 {
			fmt.Printf("lab cache: carried %d recorded pass(es) over to the new keys\n", n)
		}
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
	hits := 0
	for _, l := range res.Labs {
		if l.CacheHit {
			hits++
		}
	}
	fmt.Printf("%s verified (%d lab(s): %d from cache, %d skipped)\n", b.Digest, len(res.Labs), hits, len(res.Skipped()))
	return nil
}

var checkerIDRe = regexp.MustCompile(`^[0-9a-f]{16,64}$`)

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

// labStatus is one lab's progress line: whether it came from the cache, and if it ran, for how long and why.
func labStatus(l verify.LabResult) string {
	if l.Skipped != "" {
		return "SKIP " + l.Skipped
	}
	if l.CacheHit {
		return "PASS HIT"
	}
	verdict := "PASS"
	if len(l.Failures) > 0 {
		verdict = "FAIL"
	}
	status := fmt.Sprintf("%s RUN %s", verdict, l.Duration.Round(time.Second))
	if l.Reason != "" {
		status += " (" + l.Reason + ")"
	}
	return status
}
