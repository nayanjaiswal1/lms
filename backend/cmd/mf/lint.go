package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/lint"
	"github.com/mindforge/backend/internal/contentpipeline/release"
)

func runLint(args []string) error {
	fs := newFlagSet("lint")
	in := fs.String("in", "", "bundle course folder or .tgz (required)")
	tenant := fs.Bool("tenant", false, "apply the stricter tenant rules (image allowlist, gradable labs)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *in == "" {
		return errors.New("--in is required")
	}
	var tree bundle.Tree
	var err error
	if strings.HasSuffix(*in, ".tgz") {
		raw, rerr := os.ReadFile(*in)
		if rerr != nil {
			return fmt.Errorf("read %s: %w", *in, rerr)
		}
		tree, err = release.ReadArchive(raw)
	} else {
		tree, err = bundle.ReadDir(*in)
	}
	if err != nil {
		return err
	}
	return lintTree(tree, lint.Profile{Tenant: *tenant})
}

// lintTree prints every finding and returns an error when there are any.
func lintTree(tree bundle.Tree, p lint.Profile) error {
	fnd := lint.Check(tree, p)
	for _, f := range fnd {
		fmt.Fprintln(os.Stderr, f)
	}
	if len(fnd) > 0 {
		return fmt.Errorf("lint: %d finding(s)", len(fnd))
	}
	return nil
}
