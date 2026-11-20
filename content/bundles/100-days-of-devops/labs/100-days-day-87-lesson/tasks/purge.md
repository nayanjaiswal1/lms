Remove the secrets from every commit while keeping the four original commits (same messages, same order): use `git filter-branch` to rewrite files, then delete the backup ref and the old objects so nothing recoverable remains. `gitleaks detect` over the whole history must be clean, and none of the old secret blobs may still exist in the repository.

Finally write `/home/labuser/work/day-87/rotate.txt`: one line per credential that was exposed and must be rotated. Think about what was in those files, not only what the scanner reported.
