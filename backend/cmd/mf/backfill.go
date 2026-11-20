package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"

	"github.com/joho/godotenv"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentrelease"
	idb "github.com/mindforge/backend/internal/db"
	"github.com/mindforge/backend/internal/storage"
)

func runBackfill(args []string) error {
	fs := newFlagSet("backfill")
	bundles := fs.String("bundles", "", "directory of bundle course folders (required)")
	course := fs.String("course", "", "backfill only this course slug")
	all := fs.Bool("all", false, "backfill every course in plan order, stopping at the first failure")
	dry := fs.Bool("dry-run", false, "run everything but roll back; upload no blob")
	unbackfill := fs.String("unbackfill", "", "move this course back to the legacy tables instead (--dry-run supported)")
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

	_ = godotenv.Load()
	cfg := config.LoadMinioOnly()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return errors.New("DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := idb.Connect(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	// Name the target before any write so a wrong DATABASE_URL is caught here.
	fmt.Printf("target database: %s\ntarget storage:  %s bucket %s\n", describeDB(dbURL), cfg.MinioEndpoint, cfg.MinioPrivateBucket)
	if !*dry && !*yes {
		return errors.New("refusing to write without --yes (use --dry-run to rehearse)")
	}
	store, err := storage.NewPrivateMinioClient(cfg)
	if err != nil {
		return fmt.Errorf("blob storage: %w", err)
	}
	if !*dry && *unbackfill == "" {
		if err := store.EnsureBucket(ctx); err != nil {
			return fmt.Errorf("blob storage: %w", err)
		}
	}
	svc := contentrelease.New(pool, store)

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
	names := make([]string, 0, len(res.Counts))
	for k := range res.Counts {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		fmt.Printf("  %-22s pre=%d post=%d\n", k, res.Counts[k], res.After[k]) // Backfill aborts if post < pre
	}
}

// describeDB names a Postgres URL's host and database, never its credentials.
func describeDB(dbURL string) string {
	u, err := url.Parse(dbURL)
	if err != nil || u.Host == "" {
		return "(unparseable DATABASE_URL)"
	}
	return fmt.Sprintf("host %s db %s", u.Host, u.Path[min(1, len(u.Path)):])
}
