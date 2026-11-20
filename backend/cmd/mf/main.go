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
	case "publish":
		err = runPublish(os.Args[2:])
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
  mf verify --in BUNDLE.tgz|COURSE_DIR [--runtime docker] [--out RESULT.json]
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
  mf publish --bundles DIR (--course SLUG | --all) [--verify-result FILE|DIR]
             [--blocks-verified] [--bootstrap] [--dry-run] --yes
      Release edited bundles of backfilled first-party courses: a bundle whose
      digest is already active is a no-op; otherwise it becomes the next release
      and is activated in one transaction. The release is verified only with a
      passing result for its exact digest (mf verify --out; for --all a directory
      of <slug>.json). Labs the verifier skips (recipe/code) need --blocks-verified,
      which CI passes only after "coursegen blocks verify" succeeded.
      --bootstrap also creates a course that does not exist at all (empty
      database; needs platform-author.sql) as release #1, under the same
      attestation rules; a legacy-existing course still needs mf backfill.
  mf drift --bundles DIR --baseline FILE
      Offline: build every bundle and compare row ids and hashes with the
      baseline; non-zero exit on any difference.
  mf drift --db
      Read-only: compare the live rows of every source='bundle' course with its
      active release (DATABASE_URL, MINIO_*); non-zero exit on any difference.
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
