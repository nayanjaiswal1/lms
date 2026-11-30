package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
	"github.com/mindforge/backend/internal/contentrelease"
)

func runPublish(args []string) error {
	fs := newFlagSet("publish")
	bundles := fs.String("bundles", "", "directory of bundle course folders (required)")
	course := fs.String("course", "", "publish only this course slug")
	all := fs.Bool("all", false, "publish every bundle course in plan order, stopping at the first failure")
	vres := fs.String("verify-result", "", "`mf verify --out` JSON for --course; for --all a directory holding <slug>.json per course")
	blocks := fs.Bool("blocks-verified", false, "attest that CI's `coursegen blocks verify` stage passed (covers recipe/code labs the verifier skips); pass only after that stage succeeded")
	served := fs.String("served-images", "", "file of \"<image> <id>\" lines naming the lab images the platform serves; a verify result from other images is refused")
	bootstrap := fs.Bool("bootstrap", false, "also create courses that do not exist at all (an empty database) as release #1; legacy-existing courses still need `mf backfill`")
	dry := fs.Bool("dry-run", false, "run everything but roll back; upload no blob")
	yes := fs.Bool("yes", false, "confirm the target printed above; required for any write")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *bundles == "" {
		return errors.New("--bundles is required")
	}
	if *all == (*course != "") {
		return errors.New("exactly one of --course and --all is required")
	}
	slugs := contentrelease.BackfillOrder
	if *course != "" {
		if !slices.Contains(slugs, *course) {
			return fmt.Errorf("unknown course %q (known: %v)", *course, slugs)
		}
		slugs = []string{*course}
	}
	// Read every bundle and attestation before the first DB write.
	var servedImages map[string]string
	if *served != "" {
		var err error
		if servedImages, err = readImageIDs(*served); err != nil {
			return err
		}
	}
	trees := map[string]bundle.Tree{}
	atts := map[string]contentrelease.Attestation{}
	for _, slug := range slugs {
		tr, err := bundle.ReadDir(filepath.Join(*bundles, slug))
		if err != nil {
			return err
		}
		trees[slug] = tr
		att := contentrelease.Attestation{BlocksVerified: *blocks, ServedImages: servedImages}
		if path := *vres; path != "" {
			if *all {
				path = filepath.Join(path, slug+".json")
			}
			res, err := readVerifyResult(path)
			// With --all a course may have no result (it is a no-op when unchanged and refused otherwise).
			if err != nil && !(*all && errors.Is(err, os.ErrNotExist)) {
				return err
			}
			att.Result = res
		}
		atts[slug] = att
	}

	t, err := openTarget(!*dry, *dry || *yes)
	if err != nil {
		return err
	}
	defer t.close()
	for _, slug := range slugs {
		res, err := t.svc.PublishFirstParty(t.ctx, slug, trees[slug], atts[slug], contentrelease.PublishOptions{DryRun: *dry, Bootstrap: *bootstrap})
		if err != nil {
			return fmt.Errorf("%s: %w", slug, err)
		}
		switch {
		case !res.Changed:
			fmt.Printf("%s: already on release #%d, nothing changed\n", slug, res.Release.Seq)
		case *dry:
			fmt.Printf("%s: dry-run ok (rolled back): would activate release #%d\n", slug, res.Release.Seq)
		default:
			fmt.Printf("%s: activated release #%d created=%t\n", slug, res.Release.Seq, res.Created)
		}
	}
	return nil
}

func readVerifyResult(path string) (*verify.Result, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("--verify-result: %w", err)
	}
	var res verify.Result
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, fmt.Errorf("--verify-result %s: %w", path, err)
	}
	return &res, nil
}
