# backend/internal/qbank

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## models.go

### `package qbank`

Package qbank holds a learner's saved questions: one deduplicated copy of each question, every attempt at it, and JD analyses that map a job description onto the existing questions instead of generating a fresh duplicate set. It is part of My learning, not a separate interview feature.

Each question is linked to one knowledge point (learning_questions.(user_id, concept_key, point_key) → user_concept_state). The point owns status, level and the revision schedule; qbank keeps only the text knowledge deliberately does not store (question, model answer, takeaways, notes, attempt answers).

### `const State*`

List filter states derived from the point: weak = gap/stuck, due = srs due_at ≤ now, mastered = mastered/known, learning = learning/taught/fixed, new = new, hidden = suppressed. Lists, topics and counts start from user_concept_state and LEFT JOIN learning_questions, so every point shows up: a point without a question has an empty id, its label as title and medium importance. Suppressed points are left out unless state=hidden. This is the one list behind the merged Notebook; the knowledge points/clusters/subjects reads were removed.

### `func Mastery`

Mastery is the point level as a percentage (level × 25), so readiness and coverage read the same number the knowledge view shows. A mastered or known point counts as 100: the student has shown or said they know it, whatever level its attempts reached.

### `const createdAt`, `attemptedCond`

A question's creation reads as the earlier of its save time and the point's last attempt, and a new question for a point that already has attempts is stamped with the first of them (migration 080 did the same for existing rows), so a bulk save or re-import does not show questions as created after they were last seen or as added this week. Attempted counts points with a real hit or miss; a point that was only taught, marked known or suppressed is not an attempt.

## service.go

### `func (*Service) Save`

Serialised per user with an advisory lock ('lq:' + user) so two concurrent saves of the same question cannot both miss the match and insert twice. A match merges the new answer, takeaways and the higher importance into the existing row; otherwise knowledge.LinkPoint snaps the concept and label onto an existing point or creates one.

### `func (*Service) Update`

Changing the topic relinks the question to a point on the new concept; changing only the title keeps its point and history.

### `func (*Service) Attempt`

One transaction: knowledge.RecordTx records the attempt on the point (hit when SM-2 quality ≥ 2, at the point's current level so repeated hits can climb to mastery), then the attempt text is stored with its concept_attempt_id. The idem key is prefixed 'lq:' so it cannot collide with record_knowledge keys. App attempts without a score are AI-graded; every other source must send a score. Self-rated attempts may have an empty answer.

### `func summarize`

Readiness is mean mastery of the JD's questions; a gap is a concept under 75% mastery, ranked by importance then mastery.

## handler.go

### `func WriteError`

WriteError maps service errors to HTTP; exported so the MCP layer reports the same messages.

### `func (*Handler) RegisterRoutes`

Only the AI routes (/grade, /answer, POST /jd) sit behind practice_ai; listing, saving, self-rated attempts and reading analyses need only practice.use, so revision works without AI.

## repo.go

### `const importanceRank`

importanceRank orders importance in SQL; keep in step with importances.

### `const similarTitle`

similarTitle is the pg_trgm similarity at or above which two titles are the same question.

### `func findMatch`

findMatch returns the user's question with the same fingerprint, else the most similar title.

## qbank_db_test.go

### `near, err := svc.Save(...`

Near-identical wording is matched by trigram similarity; the existing answer is kept.

### `TestMergePoints_MovesQuestions`

Merging two knowledge points must carry their questions along, or the FK would block the merge.
