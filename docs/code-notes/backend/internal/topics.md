# backend/internal/topics

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

One owner for a user's state on a topic (`user_topics`): status, star, subject and the notes stored as
`concept_sections` note blocks. Paths, the notebook, the Learn hub, activity, profile, rewards, assignments
and the MCP tools all read and write through it. Plan: `docs/paths-notebook-merge-plan.md`.

## topics.go

### `var Statuses`

The one status vocabulary shared by topics and points. Done = taught, fixed, known, mastered (`DoneSQL`,
`IsDone`). Solved = done plus gap (`SolvedSQL`, `IsSolved`): a gap topic was finished once and is due for
another look, so it keeps its revision schedule and counts as solved in revision views.

### `func SyncFromPoints`

Recomputes the topic status from its points after an attempt (called from `knowledge.Repo.saveState`).
Precedence: any stuck point → stuck, any gap → gap, all mastered → mastered, all done → known, anything
touched → learning. A done topic is never pulled back to learning by a new, unattempted point; only a stuck
or gap point moves it off done. solved_at is set the first time it becomes done.

### `func SaveNote`

The path note is one note block per (user, topic): fingerprint `path-note`, kind `note`, source `path`.
`path_id` is the first path it was written from and is what buddy note sharing filters on; a later edit from
another path keeps the original path_id. ponytail: one path note per topic, not one per path; split by
path_id in the fingerprint if users want separate notes per path.

The trigger `learn_path_from_section` skips source `path`, so writing a path note never adds the topic
to a path.

### `func SaveQuestionNote`

A question's notes are a note block (fingerprint `question-note:<id>`, source `question`) linked through
`concept_links` (ref_type `question`). Lookup (`QuestionNoteSQL`) is by user and fingerprint only, not
concept, so the note follows a question moved to another concept. Saving an empty note deletes the block.

### `func SetSubject`

user_topics.subject mirrors where the topic's notebook page sits. It is kept in sync on notebook moves,
organize ops and note writes. The concept list itself is still built from points and sections; subject is a
fallback for path items with neither (`ListItemsWithProgress`: user_topics.subject, then the first
section's subject, then the first point's cluster). ponytail: renaming a topic key does not move its
user_topics row; a renamed topic starts fresh in paths until phase 5 adds a rename hook.

User-made path items use a uuid topic key, so a note written on one creates a notebook topic named by
that uuid. Acceptable until user items get slug keys.
