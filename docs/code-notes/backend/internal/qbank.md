# backend/internal/qbank

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func WriteError`

WriteError maps service errors to HTTP; exported so the MCP layer reports the same messages.

### `q, a, err := h.Service.Attempt(r.Context(), c.UserID, chi.URLParam(r, "id"),`

The app is always AI-graded; only Claude (via MCP) may supply its own score.

## models.go

### `package qbank`

Package qbank is the interview question bank: one deduplicated copy of each question a user prepares, every attempt at it, and JD analyses that map a job description onto the bank instead of generating a fresh, duplicate set.

## qbank_db_test.go

### `again, err := svc.Save(ctx, u, nil, SaveInput{Topic: "postgresql", Title: "what `

Same question, different case/punctuation, lower-cased topic, now with an answer and higher importance.

### `near, err := svc.Save(ctx, u, nil, SaveInput{Topic: "PostgreSQL", Title: "What i`

Near-identical wording is matched by trigram similarity; the existing answer is kept.

### `diff, err := svc.Save(ctx, u, nil, SaveInput{Topic: "postgresql", Title: "Explai`

A different question in a reused topic keeps the existing topic spelling.

### `theirs, err := svc.Save(ctx, other, nil, SaveInput{Topic: "PostgreSQL", Title: "`

Another user's bank is separate.

### `{100, StatusMastered, 90},`

mean of the last three only

## repo.go

### `const importanceRank`

importanceRank orders importance in SQL; keep in step with importances.

### `const similarTitle`

similarTitle is the pg_trgm similarity at or above which two titles are the same question.

### `func findMatch`

findMatch returns the user's question with the same fingerprint, else the most similar title.

### `func canonicalTopic`

canonicalTopic reuses the user's existing spelling of a topic ("postgresql" -> "PostgreSQL").

### `func mergeInto`

mergeInto fills what the existing question lacks: an empty answer, new takeaways, a higher importance.

### `func Priority`

Priority is what to study next: unmastered questions, most important and weakest first.

### `func AddAttempt`

AddAttempt stores one attempt and refreshes the question's derived fields in one transaction. duplicate is true when idemKey was already used; nothing changes then.

### `q, err = r.Get(ctx, userID, questionID)`

Either the question isn't the user's, or the idem key was seen before.

### `q, err = scanQuestion(tx.QueryRow(ctx, 'WITH recent AS (`

mastery = mean of the last three scores; status follows the latest score.

## service.go

### `func Fingerprint`

Fingerprint is the dedupe key of a title: case, punctuation and spacing don't make a new question.

### `func Save`

Save adds a question unless the user already has it (same fingerprint or a near-identical title); then the existing one is enriched with what it lacks and returned with Duplicate set.

### `if _, err := db.Exec(ctx, 'SELECT pg_advisory_xact_lock(hashtext('iq:' || $1))',`

Serialise saves of one user so two concurrent near-duplicates can't both insert.

### `_ = in.clean()`

only normalises takeaways here; topic/title are placeholders

### `func Attempt`

Attempt records an answer. From the app (no score given) the answer is AI-graded; Claude, which already assessed it in conversation, passes its own score and feedback.

### `func noteKnowledge`

noteKnowledge feeds the attempt into the learning memory so weak concepts show up in get_learning_context and revision plans too, not only on this page.

### `func GenerateAnswer`

GenerateAnswer writes a model answer for a question that has none yet.

### `func AnalyzeJD`

AnalyzeJD maps a job description onto the bank: the AI lists the questions the role needs, each is matched against the bank, and only genuinely new ones are created.

### `continue`

skip a malformed AI item rather than failing the whole analysis

### `func summarize`

summarize derives readiness, per-topic coverage and the weakest topics from the linked questions.
