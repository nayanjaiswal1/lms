package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
)

func runImportLegacy(args []string) error {
	fs := newFlagSet("import-legacy")
	in := fs.String("in", "../content/courses", "legacy canonical courses directory")
	tr := fs.String("translations", "../content/translations", "legacy translations directory (empty to skip)")
	out := fs.String("out", "", "output directory for bundle folders (required)")
	only := fs.String("course", "", "convert only this course slug")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return errors.New("--out is required")
	}
	if *only != "" && !bundle.ValidSlug(*only) {
		return fmt.Errorf("invalid --course %q", *only)
	}

	if err := bundle.CleanStale(*out); err != nil {
		return err
	}

	names := []string{*only}
	if *only == "" {
		entries, err := os.ReadDir(*in)
		if err != nil {
			return fmt.Errorf("read %s: %w", *in, err)
		}
		names = nil
		for _, e := range entries {
			if e.IsDir() {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
	}

	var failed []string
	for _, name := range names {
		if err := convert(*in, *tr, *out, name); err != nil {
			fmt.Fprintf(os.Stderr, "mf import-legacy: %s: %v\n", name, err)
			failed = append(failed, name)
			continue
		}
		fmt.Printf("mf import-legacy: %s ok\n", name)
	}
	if len(failed) > 0 {
		return fmt.Errorf("%d course(s) failed: %s", len(failed), strings.Join(failed, ", "))
	}
	return nil
}

func convert(in, tr, out, name string) error {
	src, err := bundle.LoadLegacy(in, tr, name)
	if err != nil {
		return err
	}
	tree, err := bundle.FromCanonical(src)
	if err != nil {
		return err
	}
	dst := filepath.Join(out, name)
	if err := bundle.WriteDir(dst, tree); err != nil {
		return err
	}
	disk, err := bundle.ReadDir(dst)
	if err != nil {
		return err
	}
	got, err := bundle.ToCanonical(disk)
	if err != nil {
		return fmt.Errorf("re-read: %w", err)
	}
	if diff := bundle.Diff(src, got); len(diff) > 0 {
		return fmt.Errorf("not lossless:\n  %s", strings.Join(diff, "\n  "))
	}
	return nil
}
