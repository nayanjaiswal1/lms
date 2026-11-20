package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentrelease"
)

func runBackfill(args []string) error {
	fs := newFlagSet("backfill")
	bundles := fs.String("bundles", "", "directory of bundle course folders (required)")
	course := fs.String("course", "", "backfill only this course slug")
	all := fs.Bool("all", false, "backfill every course in plan order, stopping at the first failure")
	dry := fs.Bool("dry-run", false, "run everything but roll back; upload no blob")
	unbackfill := fs.String("unbackfill", "", "move this course back to the legacy tables instead (--dry-run supported)")
	adopt := fs.Bool("adopt-bundle", false, "the bundle wins over a stale legacy seed: rewrite rows and translations whose values differ (default: abort); extra or deleted rows still abort")
	pending := fs.Bool("pending", false, "with --all: skip a course that is absent or already on a bundle (rollout step of every deploy; a no-op once migrated)")
	yes := fs.Bool("yes", false, "confirm the target printed above; required for any write")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *unbackfill != "" && (*course != "" || *all) {
		return errors.New("--unbackfill takes no other selection flag")
	}
	if *unbackfill == "" {
		if *bundles == "" {
			return errors.New("--bundles is required")
		}
		if *all == (*course != "") {
			return errors.New("exactly one of --course and --all is required")
		}
	}
	slugs := contentrelease.BackfillOrder
	if *course != "" {
		if !slices.Contains(slugs, *course) {
			return fmt.Errorf("unknown course %q (known: %v)", *course, slugs)
		}
		slugs = []string{*course}
	}
	if *unbackfill != "" && !slices.Contains(slugs, *unbackfill) {
		return fmt.Errorf("unknown course %q (known: %v)", *unbackfill, slugs)
	}
	// Read and build every bundle before the first DB write.
	trees := map[string]bundle.Tree{}
	if *unbackfill == "" {
		for _, slug := range slugs {
			t, err := bundle.ReadDir(filepath.Join(*bundles, slug))
			if err != nil {
				return err
			}
			trees[slug] = t
		}
	}

	t, err := openTarget(!*dry && *unbackfill == "", *dry || *yes)
	if err != nil {
		return err
	}
	defer t.close()
	ctx, svc := t.ctx, t.svc
	if *adopt {
		svc.AdoptBundle()
	}

	if *unbackfill != "" {
		enr, sess, err := svc.Unbackfill(ctx, *unbackfill, *dry)
		if err != nil {
			return err
		}
		verb := "back to legacy"
		if *dry {
			verb = "dry-run ok (rolled back): would go back to legacy"
		}
		fmt.Printf("%s: %s (unpinned %d enrollments, %d lab sessions)\n", *unbackfill, verb, enr, sess)
		return nil
	}
	for _, slug := range slugs {
		if *pending {
			legacy, err := svc.IsLegacy(ctx, slug)
			if err != nil {
				return fmt.Errorf("%s: %w", slug, err)
			}
			if !legacy {
				fmt.Printf("%s: not on the legacy tables, skipped\n", slug)
				continue
			}
		}
		var res contentrelease.BackfillResult
		if *dry {
			res, err = svc.BackfillDryRun(ctx, slug, trees[slug])
		} else {
			res, err = svc.Backfill(ctx, slug, trees[slug])
		}
		if err != nil {
			return fmt.Errorf("%s: %w", slug, err)
		}
		printBackfill(slug, res, *dry)
	}
	return nil
}

func printBackfill(slug string, res contentrelease.BackfillResult, dry bool) {
	if res.Already {
		fmt.Printf("%s: already on release #%d, nothing changed\n", slug, res.Release.Seq)
		return
	}
	verb := "backfilled"
	if dry {
		verb = "dry-run ok (rolled back)"
	}
	fmt.Printf("%s: %s release #%d created=%t pinned %d enrollments, %d lab sessions\n",
		slug, verb, res.Release.Seq, res.Created, res.Enrolled, res.Sessions)
	if res.Rewrote != "" {
		fmt.Printf("  adopted bundle values: %s\n", res.Rewrote)
	}
	if len(res.Adopted) > 0 {
		fmt.Printf("  adopted bundle text for %d translation(s): %s\n", len(res.Adopted), strings.Join(res.Adopted, ", "))
	}
	names := make([]string, 0, len(res.Counts))
	for k := range res.Counts {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		fmt.Printf("  %-22s pre=%d post=%d\n", k, res.Counts[k], res.After[k]) // Backfill aborts if post < pre
	}
}
