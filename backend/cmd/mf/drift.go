package main

import (
	"errors"
	"fmt"

	"github.com/mindforge/backend/internal/contentpipeline/drift"
)

func runDrift(args []string) error {
	fs := newFlagSet("drift")
	bundles := fs.String("bundles", "", "directory of bundle course folders (offline mode)")
	base := fs.String("baseline", "", "baseline-ids.json to compare with (offline mode)")
	db := fs.Bool("db", false, "compare the live rows of every bundle course with its active release (read-only; DATABASE_URL + MINIO_*)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *db {
		if *bundles != "" || *base != "" {
			return errors.New("--db takes no --bundles/--baseline")
		}
		return runDriftDB()
	}
	if *bundles == "" || *base == "" {
		return errors.New("--bundles and --baseline are required (or --db)")
	}
	n, err := drift.CheckDir(*bundles, *base)
	if err != nil {
		return err
	}
	fmt.Printf("mf drift: %d rows match the baseline\n", n)
	return nil
}

// runDriftDB writes nothing: it needs no --yes, and the target is printed first.
func runDriftDB() error {
	t, err := openTarget(false, true)
	if err != nil {
		return err
	}
	defer t.close()
	rep, err := t.svc.CheckDrift(t.ctx)
	if err != nil {
		return err
	}
	for _, m := range rep.Mismatch {
		fmt.Println("DRIFT", m)
	}
	if len(rep.Mismatch) > 0 {
		return fmt.Errorf("%d of %d bundle courses differ from their active release", len(rep.Mismatch), rep.Checked)
	}
	fmt.Printf("mf drift --db: %d bundle courses match their active release\n", rep.Checked)
	return nil
}
