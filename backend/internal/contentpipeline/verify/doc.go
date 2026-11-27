// Package verify proves that the labs of a content bundle are gradable before
// the bundle is ingested.
//
// What each lab kind checks (every check runs in a throwaway sandbox on a
// network-less runtime, over three fixed seeds, with TZ=UTC and, when the
// image ships faketime, a frozen clock):
//
//   - terminal, guided, sandbox (container labs): setup_script and starter
//     files are applied, then
//     untouched: every verification_script must FAIL on the pristine starter;
//     solve:     each task's solution_script runs in order and that task's
//     verification_script must then PASS;
//     cheat:     every verification_script must FAIL on an empty sandbox (no
//     setup, no starter files), i.e. it cannot be satisfied by doing nothing.
//   - recipe labs (debug labs built from lab blocks): need the block tree, so
//     they are reported as skipped here; Recipe verifies them (fix passes,
//     untouched and cheat fail) via labbuild.VerifyLocal.
//   - code labs (graded by the Piston executor, not a container) and labs with
//     no gradable task: reported as skipped.
//
// Skipped labs are listed in Result.Skipped, never counted as verified;
// LabResult.SkipKind says which other check covers one.
//
// First-party runs cache each passed container lab (DirCache, LabKey). The key
// holds the lab's own image id, its runtime class and the checker id: a hash of
// this package's source closure (scripts/checker-id.sh), so editing the
// verifier or the sandbox code invalidates old passes without a version bump.
package verify
