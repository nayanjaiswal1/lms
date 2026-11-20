// Command mf is the content-bundle CLI (folder format of
// internal/contentpipeline/bundle).
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "import-legacy":
		err = runImportLegacy(os.Args[2:])
	case "baseline":
		err = runBaseline(os.Args[2:])
	case "build":
		err = runBuild(os.Args[2:])
	case "backfill":
		err = runBackfill(os.Args[2:])
	case "drift":
		err = runDrift(os.Args[2:])
	case "verify":
		err = runVerify(os.Args[2:])
	case "-h", "--help", "help":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "mf: unknown subcommand %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "mf %s: %v\n", os.Args[1], err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `mf — MindForge content bundle CLI

Usage:
  mf build --in COURSE_DIR --out DIR
      Validate a bundle folder (renders SQL through the generator), then write
      DIR/<course>.bundle.tgz and DIR/<course>.manifest.json; prints the digest.
  mf verify --in BUNDLE.tgz|COURSE_DIR [--runtime docker]
      Run every container lab of a bundle in network-less sandboxes over three
      seeds: the solution must pass, the untouched starter and an empty sandbox
      must fail. Needs the lab images locally. Recipe and code labs are skipped.
  mf baseline --in SQL_DIR --out FILE
      Extract per-row ids and hashes from generated SQL (parity oracle).
  mf backfill --bundles DIR (--course SLUG | --all) [--dry-run]
  mf backfill --unbackfill SLUG
      Move legacy first-party courses onto release #1 of their bundle (plan
      order for --all; stops at the first failure). Uses DATABASE_URL and the
      MINIO_* blob storage env. --dry-run rolls back and uploads nothing.
  mf drift --bundles DIR --baseline FILE
      Offline: build every bundle and compare row ids and hashes with the
      baseline; non-zero exit on any difference.
  mf import-legacy [--in DIR] [--translations DIR] --out DIR [--course SLUG]
      Convert legacy canonical courses (and loose translations
      <course>/<path>.<lang>.md -> i18n/<lang>/<path>.md) into bundle folders
      at --out/<course>/, replacing each atomically. Every folder is re-read and
      deep-compared with its source; exits non-zero on any difference.
      Defaults: --in ../content/courses --translations ../content/translations
`)
}

func newFlagSet(name string) *flag.FlagSet {
	return flag.NewFlagSet(name, flag.ContinueOnError)
}
