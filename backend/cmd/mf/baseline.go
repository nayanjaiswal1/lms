package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/mindforge/backend/internal/contentpipeline/baseline"
)

func runBaseline(args []string) error {
	fs := newFlagSet("baseline")
	in := fs.String("in", "", "directory of generated <course>.sql fixtures (required)")
	out := fs.String("out", "", "path to write baseline-ids.json (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *in == "" || *out == "" {
		return errors.New("--in and --out are required")
	}
	rows, n, err := baseline.Collect(*in)
	if err != nil {
		return err
	}
	buf, err := baseline.Marshal(rows)
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, buf, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", *out, err)
	}
	fmt.Fprintf(os.Stderr, "mf baseline: %d rows from %d fixtures -> %s\n", len(rows), n, *out)
	return nil
}
