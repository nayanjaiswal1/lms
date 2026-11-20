package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/lint"
	"github.com/mindforge/backend/internal/contentpipeline/release"
)

func runBuild(args []string) error {
	fs := newFlagSet("build")
	in := fs.String("in", "", "bundle course folder (required)")
	out := fs.String("out", "", "output directory (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *in == "" || *out == "" {
		return errors.New("--in and --out are required")
	}
	tree, err := bundle.ReadDir(*in)
	if err != nil {
		return err
	}
	if err := lintTree(tree, lint.Profile{}); err != nil {
		return err
	}
	b, err := release.Build(tree)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", *out, err)
	}
	course := b.Manifest.Course
	if err := os.WriteFile(filepath.Join(*out, course+".bundle.tgz"), b.Archive, 0o644); err != nil {
		return fmt.Errorf("write bundle: %w", err)
	}
	if err := os.WriteFile(filepath.Join(*out, course+".manifest.json"), b.ManifestBytes, 0o644); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}
	fmt.Println(b.Digest)
	return nil
}
