# backend/internal/objective

Fill-in-the-blank and code-ordering content, validation and grading (#787). A leaf package because both
`assessment` and `contentpipeline/canonical` need it, and `assessment` already depends on the pipeline through `courses`.

- `Blank.accepts`: whitespace is collapsed, case is ignored unless `case_sensitive`, and `tolerance` compares numbers. Each blank is worth points / blanks, so a wrong blank never costs more than its own share.
- `GradeCodeOrder` compares block text, not ids, so two identical lines (closing braces) can be swapped freely. A block id counts once.
- `assessment.shuffleBlocks` derives the order from attempt id + question id, so nothing extra is stored and review rebuilds the same order. If the shuffle lands on the solved order it is rotated by one.
