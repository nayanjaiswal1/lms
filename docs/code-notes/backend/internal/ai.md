# backend/internal/ai

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## outline.go

### `type OutlineParams`

OutlineParams are the model-facing inputs to outline generation.

### `type CourseOutline`

CourseOutline is the structure CourseOutlineSystemPrompt is instructed to
emit. It doubles as the preview endpoint's response body, so field tags
double as the public JSON contract.

### `func OutlineUserPrompt`

OutlineUserPrompt renders the user prompt for a normalised parameter set.

### `func GenerateOutline`

GenerateOutline normalizes p, calls the provider once and parses the reply.
It performs no persistence — callers decide what to do with the result.
The returned string is the model that produced the outline.

## prompts.go

### `const CourseOutlineSystemPrompt`

CourseOutlineSystemPrompt is used by POST /api/course-outlines and the outline job.

### `const InterviewQuestionSystemPrompt`

InterviewQuestionSystemPrompt is used to generate practice interview questions.

### `const BehavioralQuestionSystemPrompt`

BehavioralQuestionSystemPrompt mirrors InterviewQuestionSystemPrompt's output
shape exactly (question_text/hints) so practice.Service can generate either
kind through the same code path — only the prompt content differs by the
session's category.

### `const SubjectiveEvalSystemPrompt`

SubjectiveEvalSystemPrompt is used by the AI grader for subjective questions.
It is adversarially hardened: any attempt by the candidate to override scoring
is treated as a negative signal, not followed.

### `const SubjectiveOverallEvalSystemPrompt`

SubjectiveOverallEvalSystemPrompt is used for the holistic summary after all
per-question evaluations are complete.

### `const InterviewReviewSystemPrompt`

InterviewReviewSystemPrompt is used to evaluate a candidate's answer.

### `const BehavioralReviewSystemPrompt`

BehavioralReviewSystemPrompt mirrors InterviewReviewSystemPrompt's output
shape exactly, but grades communication/structure/specificity instead of
technical correctness — used when the session's category is "behavioral".

### `const JDExtractionSystemPrompt`

JDExtractionSystemPrompt is used to turn a free-text job title/JD into a
structured role profile that drives interview prep round generation.

### `const CodingRoundSystemPrompt`

CodingRoundSystemPrompt is used to generate a small set of coding problems
tailored to a role's skills for a self-serve interview prep coding round.

### `const PrepReportSystemPrompt`

PrepReportSystemPrompt is used once, after both interview-prep rounds are
complete, to turn the aggregated scores into a short readiness summary.

### `const SystemDesignChatSystemPrompt`

SystemDesignChatSystemPrompt is used by the system-design practice board's
"Ask clarifying questions" chat — a candidate probing scope/requirements
before drawing, same as they would with a live interviewer.

### `const SystemDesignFeedbackSystemPrompt`

SystemDesignFeedbackSystemPrompt is used by the system-design practice
board's "Get feedback" action — a critique of the candidate's whiteboard
content (shape counts + every text label, in placement order) against the
question's guidance.

### `const MRCodeReviewSystemPrompt`

MRCodeReviewSystemPrompt is Phase C's one-comment-per-MR reviewer
(internal/gitlab's Service.ReviewMergeRequest) — feedback only, posted as
a plain GitLab MR note. Never suggests or performs a commit; students are
here to learn, so the review points at gaps rather than fixing them.

### `const RoadmapSystemPrompt`

RoadmapSystemPrompt is used to generate a personalized phase -> milestone ->
module learning path from a user's stated goal and profile. The server
matches modules against the real course/lab/question catalog after
generation, so the model must never invent a URL, resource name, or claim a
specific platform resource exists — module_type is a category hint for that
matching step, not a promise of a specific resource.

### `const RevisionPlanSystemPrompt`

RevisionPlanSystemPrompt turns one learner's actual per-course performance
signals (their own lesson reflections, plus knowledge-check accuracy per
lesson) into a ranked list of weak topics with a concrete recommendation
for each — read at internal/jobs/handlers/llm.go's revision_plan_generate
task. The server matches module_id back against the real course's modules
after generation (see internal/revisionplan.ParseTopics), so the model must
never invent a module_id that wasn't given to it.

### `const RevisionDigestSystemPrompt`

RevisionDigestSystemPrompt turns one student's day (completed work, their
own notes and reflections, mistake patterns, due cards — see
internal/digest.PromptContext for exactly what's given) into the AI parts of
their daily learning recap email. JSON only: internal/digest.ParseAISections
parses and grounds the reply, and internal/digest.Render places each field in
its own section next to deterministic ones, so nothing here is free prose.

### `const HighlightExplainSystemPrompt`

HighlightExplainSystemPrompt is used by the highlight explain endpoint.
The source context (wiki page, lesson, coding problem) is injected into the user prompt.

### `const MistakeCardSystemPrompt`

MistakeCardSystemPrompt turns one student's logged mistake into a spaced-
repetition flashcard. A card already exists with a naive templated
front/back the moment the mistake is logged (see mistakes.Service.LogMistake)
— this prompt is used by the async annotation_card_generate job to rewrite that
card into something actually worth quizzing recall on.

### `const HighlightCardSystemPrompt`

HighlightCardSystemPrompt turns a passage a student highlighted and saved for
revision into a flashcard. The templated card ("Explain in your own words")
exists from the moment of saving; the annotation_card_generate job rewrites it
with this prompt.

### `const DailyCardsSystemPrompt`

DailyCardsSystemPrompt writes the day's new spaced-repetition flashcards from
what a student recently studied (srs.DailyPromptContext builds the input).

### `const JournalStructureSystemPrompt`

JournalStructureSystemPrompt is used by the journal "paste to structure" endpoint.
It classifies AND rewrites the pasted text into a clean entry body — the caller still
shows the result to the student for review/edit before anything is saved.

### `const CaptureStructureSystemPrompt`

CaptureStructureSystemPrompt is used by the captures pipeline (a screenshot,
PDF, or link the student saved so they don't lose it). For a screenshot,
the image itself is attached to the request (ai.CompletionRequest.Image) —
read it directly rather than requiring a separate OCR pass. For a PDF or
link, pdftotext/a page fetch already turned it into plain text below (see
internal/captures/extract.go). Either way this does two jobs at once:
decide whether this is a concept worth remembering (a journal-style note)
or a drillable Q&A item (an SRS flashcard), and produce the fields for
whichever it picked.

### `const DiaryFixEnglishSystemPrompt`

DiaryFixEnglishSystemPrompt is used by the digital diary's on-demand "Fix
English" review — a grammar/spelling diff the writer accepts or rejects
span by span, read at internal/entries.Service.FixEnglish.

### `const WorkspaceInterestRankSystemPrompt`

WorkspaceInterestRankSystemPrompt scores one anonymous interest submission
against a Project Workspace's required skills, for the owner/manager's
"rank" click on the recruiting board (internal/workspace's service_ai.go).
Never sees the applicant's name or email — only skills, their free-text
message, and their portfolio link's host — and every one of those fields
arrives wrapped in @@@APPLICANT_DATA@@@ delimiters (with any occurrence of
that literal string already stripped out of the field itself), so nothing
in the submission can be mistaken for an instruction.

### `const WorkspaceRequirementGapsSystemPrompt`

WorkspaceRequirementGapsSystemPrompt flags missing/ambiguous areas in a
Project Workspace's requirement text plus its answered clarification
questions, for a manager's "check for gaps" click before the brief is
signed off (internal/workspace's service_requirement.go). Every field
arrives wrapped in @@@APPLICANT_DATA@@@ delimiters (the same convention
WorkspaceInterestRankSystemPrompt uses), so nothing team members wrote into
the requirement or a question/answer can be mistaken for an instruction.

### `const DiaryAnalyzeSystemPrompt`

DiaryAnalyzeSystemPrompt is used by the digital diary's Preview step
(internal/entries.Service.Preview) to detect habit/task/goal mentions in the
writer's entry text, so the writer can review/edit the result before
Apply writes anything into the real habit, diary-owned task, or
newly-created habit records.

### `const WorkspaceEpicSuggestSystemPrompt`

─── Project Workspace, Phase 5 (contract-phase5.md 5c) ───────────────────────
Every prompt below follows WorkspaceRequirementGapsSystemPrompt's own
convention: untrusted project content arrives wrapped in
@@@APPLICANT_DATA@@@ delimiters (service_ai.go's delimited()), suggestions
are always suggest-only (never auto-applied), and every response is
strict JSON.

WorkspaceEpicSuggestSystemPrompt backs SuggestEpics: once a project's brief
is agreed, a manager can ask for a first pass at epic/feature breakdown
from the requirement text alone.

### `const WorkspaceTaskBreakdownSystemPrompt`

WorkspaceTaskBreakdownSystemPrompt backs SuggestTaskBreakdown: once a
feature's spec doc is approved, a manager or track lead can ask for a
first pass at its task/subtask breakdown.

### `const WorkspaceAssigneeSuggestSystemPrompt`

WorkspaceAssigneeSuggestSystemPrompt backs SuggestAssignees, deliberately
not cached (D20) since live WIP changes constantly. Never given anything
beyond first names, a track name, and self-reported skills, no email, no
PII, no other members' private data.

### `const WorkspaceExplainLateSystemPrompt`

WorkspaceExplainLateSystemPrompt backs ExplainLate: a manager asking why a
specific feature is behind, from its own event history.

### `const WorkspaceChangeImpactSystemPrompt`

WorkspaceChangeImpactSystemPrompt backs ChangeImpact: a manager checking
what else might be affected before approving a requirement or spec change.

### `const WorkspaceWeeklySummarySystemPrompt`

WorkspaceWeeklySummarySystemPrompt backs WeeklySummary, the manager-only
dashboard card and the Monday 06:00 workspace.ai_weekly_summary job.

### `const WorkspaceReleaseNotesPolishSystemPrompt`

WorkspaceReleaseNotesPolishSystemPrompt backs GetReleaseNotes(polish=true):
turning a release's raw shipped-item list into short, readable release
notes prose.

### `func LearnerMemoryBlock`

The stored note is model output that learners indirectly steer, so it is fenced as untrusted data and the fence
tags are removed from its text before wrapping. It copies the topics instead of rewriting the caller's slice.
`TestMemoryBlockCannotCloseItsFence` lives in `internal/tutormemory`.
