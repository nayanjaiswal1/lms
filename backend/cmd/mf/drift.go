package main

import (
	"errors"
	"fmt"

	"github.com/mindforge/backend/internal/contentpipeline/drift"
)

func runDrift(args []string) error {
	fs := newFlagSet("drift")
	bundles := fs.String("bundles", "", "directory of bundle course folders (required)")
	base := fs.String("baseline", "", "baseline-ids.json to compare with (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *bundles == "" || *base == "" {
		return errors.New("--bundles and --baseline are required")
	}
	n, err := drift.CheckDir(*bundles, *base)
	if err != nil {
		return err
	}
	fmt.Printf("mf drift: %d rows match the baseline\n", n)
	return nil
}
