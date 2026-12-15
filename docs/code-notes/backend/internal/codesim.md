# internal/codesim

Feature doc: [docs/code-similarity.md](../../../code-similarity.md).

- `fingerprint.go` `Tokens`: string literals stay whole tokens, so a comment marker inside a string never truncates code. Triple quotes are matched for Python docstrings. An unterminated `"`/`'` literal stops at the newline, so one bad quote doesn't swallow the rest of the file.
- `record.go` `Record`: candidates are read, then one CTE inserts the fingerprint and the flag together. Callers run it in the same transaction as the submission insert (`codingpractice.saveSubmission`, `assessment.Repo.RecordCodingSubmission`). Two answers submitted at the same instant don't see each other; the next accepted answer from either side will. ponytail: an O(500 × shingles) scan per accepted submission; move to MinHash/LSH buckets if a question passes ~10k accepted answers.
- `code_fingerprints` has one nullable FK per submission table, with `num_nonnulls(...) = 1`, so cascades clean up instead of leaving polymorphic orphans. `code_fingerprint_details` (view) resolves the user, code and context title for whichever FK is set.
