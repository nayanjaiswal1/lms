# backend/internal/ai

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## anthropic.go

### `type anthropicMessage`

Content is a string for a plain text message, or []anthropicContentBlock
when an image is attached — Anthropic's API accepts either shape.

### `type anthropicImageSource`

"base64"

### `func (AnthropicProvider) CountTokens`

CountTokens asks POST /v1/messages/count_tokens for req's input size on p.model.

## apierror.go

### `const maxAPIErrorLen`

maxAPIErrorLen bounds an upstream error message kept on a job row.

### `const statusOverloaded`

statusOverloaded is Anthropic's non-standard "overloaded" status.

### `type APIError`

APIError is a non-200 answer from an LLM provider.

from the Retry-After header; 0 when absent

### `func (APIError) Throttled`

Throttled reports whether the same request can succeed later: rate limit,
exhausted quota, or a provider or gateway that is temporarily unavailable.

### `func newAPIError`

newAPIError reads the provider's message from body. Gemini's OpenAI-compatible
endpoint wraps errors in an array, so both shapes are accepted; anything else
(a proxy's HTML page) is kept as raw text.

The message is stored in a text column, which rejects invalid UTF-8 and NUL.

### `func parseRetryAfter`

parseRetryAfter accepts both header forms: delay seconds and an HTTP date.

## apierror_test.go

### `func TestProviderErrorBodies`

Whatever shape the error body has, the status and a message must survive
instead of surfacing as a parse error.

## embed.go

### `const embedHTTPTimeout`

embedHTTPTimeout is short on purpose: embeddings only refine a duplicate check that has a trigram
fallback, so a slow upstream must not hold a tool call.

### `type Embedder`

Embedder turns texts into vectors, one per text, in order.

### `type openAIEmbedder`

openAIEmbedder calls an OpenAI-compatible POST {baseURL}/embeddings.

### `func NewEmbedder`

NewEmbedder returns nil (embeddings disabled) unless both baseURL and model are set. dims > 0 asks the
endpoint for that vector size; 0 keeps the model's own.

### `const embedMaxInputs`

embedMaxInputs is the most texts sent in one request; 100 is the smallest batch limit among the
OpenAI-compatible endpoints in use (Gemini's).

### `func (openAIEmbedder) Embed`

Embed returns one vector per text, sending them in requests of up to embedMaxInputs.

## embed_test.go

### `func TestEmbedder_OrderBatchingAndErrors`

Vectors come back in input order whatever order the endpoint lists them in, across request batches, and an
upstream error is an error rather than empty vectors.

reversed, each vector carrying its text's number

## external_test.go

### `type redirectTransport`

redirectTransport sends every request to target, so the Anthropic provider
(whose URL is a package constant) can be pointed at an httptest server.

## gemini.go

### `type openAIMessage`

Content is a string for a plain text message, or []openAIContentPart when
an image is attached — the OpenAI-compatible vision format Gemini accepts
through this endpoint.

### `const geminiOpenAISuffix`

geminiOpenAISuffix ends Google's OpenAI-compatible base URL; the native
Gemini API (which has countTokens) lives at the same URL without it.

### `func (GeminiProvider) CountTokens`

CountTokens asks the native Gemini API's models/{model}:countTokens for
req's input size. Only Google's own endpoint has it: any other
OpenAI-compatible base URL returns ErrTokenCountUnsupported.

## noop.go

### `type NoopProvider`

NoopProvider is returned when LLM_PROVIDER=disabled.
All calls return ErrAIDisabled so callers can gate on Available() first.

## outline.go

### `const DefaultOutlineLevel, DefaultOutlineModuleCount, MaxOutlineModuleCount, ...`

Course-outline generation runs in two places: the instructor's sync preview
endpoint (which returns the outline for review and writes nothing) and the
llm.task job that persists it. Every
decision they share lives here.

DefaultOutlineLevel is the difficulty used when the caller supplies none.

DefaultOutlineModuleCount is used when the caller asks for no (or a
non-positive) number of modules.

MaxOutlineModuleCount caps the module count — the model is prompted with
this many, so raising it must happen in exactly one place.

MaxOutlineTopicChars bounds the topic line after sanitisation, so a
pasted job description cannot blow up the prompt.

### `var ErrOutlineTopicRequired, ErrOutlineUnparsable`

ErrOutlineTopicRequired means the topic was empty once sanitised.

ErrOutlineUnparsable means the model returned something that is not a
course outline — callers distinguish it from a transport failure.

### `type OutlineParams`

OutlineParams are the model-facing inputs to outline generation.

### `func (OutlineParams) Normalize`

Normalize applies the shared defaults and clamps. It is the only place the
default level, default module count and module cap are decided.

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

## provider.go

### `const llmHTTPTimeout`

llmHTTPTimeout bounds every provider HTTP call so a hung upstream cannot pin
a request goroutine (and its DB connections) indefinitely.

### `var ErrAIDisabled`

ErrAIDisabled is returned when LLM_PROVIDER=disabled.

### `var ErrTokenCountUnsupported`

ErrTokenCountUnsupported is returned by CountTokens when the configured
endpoint has no token-counting API (an OpenAI-compatible base URL other
than Google's); callers budget with an estimate instead.

### `type LLMProvider`

LLMProvider is the provider-agnostic interface for all LLM calls.

Available reports whether the provider is configured and can serve requests.

Complete sends a completion request and returns the response.

CountTokens returns how many input tokens req's system and user prompt
cost on the configured model, without running a completion.

### `type CompletionRequest`

CompletionRequest describes a single LLM request.

JSONMode instructs the provider to return valid JSON only.

Image, if set, attaches one image alongside UserPrompt as a vision
input — used by the captures pipeline to have the model read a
screenshot directly instead of running a separate OCR pass.

Feature names the product feature making the call (e.g. "interviewprep.report")
for usage and cost attribution; empty is recorded as "unknown".

### `type ImageInput`

ImageInput is a single image attached to a CompletionRequest.

Base64 is the raw base64-encoded image bytes — no "data:" URL prefix.

MediaType is the image's MIME type, e.g. "image/png", "image/jpeg".

### `type CompletionResponse`

CompletionResponse carries the LLM response and token usage.

### `type UsageStats`

UsageStats reports token consumption for cost tracking.

### `func NewProvider`

NewProvider constructs the LLMProvider selected by provider name.
provider: "anthropic" | "gemini" | "disabled"

## quota.go

### `var ErrQuotaExceeded`

ErrQuotaExceeded is returned by a QuotaProvider when the calling user has
used up their LLM budget.

### `type Allower`

Allower is the sliding-window limiter a QuotaProvider spends from.
*ratelimit.Limiter satisfies it.

### `type QuotaTrip`

QuotaTrip records, per request, that the quota rejected an LLM call, so the
HTTP layer can answer 429 whatever error the calling handler chose to
surface.

### `func (QuotaTrip) Tripped`

Tripped reports whether a call in this request was rejected by the per-user
quota or the org's monthly budget.

### `func (QuotaTrip) BudgetTripped`

BudgetTripped reports whether the rejection was the org's monthly budget
(as opposed to the user's call quota), so the client can say which.

### `func WithQuotaUser`

WithQuotaUser attributes LLM calls made with the returned context to userID
and returns the trip recorder for the request. Calls without a user (background
jobs) are not metered here.

### `type QuotaProvider`

QuotaProvider wraps an LLMProvider with a per-user hourly and daily call cap.

### `func NewQuotaProvider`

NewQuotaProvider caps each user at perHour and perDay completions.

### `func (QuotaProvider) Complete`

Complete spends one unit of the caller's quota before delegating.

## quota_test.go

### `func TestQuotaProvider_BlocksOverBudgetAndTripsRequest`

Noop inner returns ErrAIDisabled, which proves the call was delegated.

### `type countingProvider`

countingProvider counts the completions that actually reached the model.

### `func TestQuotaProvider_ConcurrentCallsNeverExceedLimit`

The quota is a sliding-window limiter (Redis, with an in-process fallback),
not a DB counter. Pointing the real limiter at an unreachable Redis drives
the production outage path: 60 concurrent callers against a budget of 7
must let exactly 7 through to the model, never more.

## sanitize.go

### `func SanitizeTopic`

SanitizeTopic prepares a user-supplied topic string for LLM consumption.
Strips HTML tags, collapses whitespace, and caps at maxLen runes.

### `func SanitizeAnswer`

SanitizeAnswer prepares a user-supplied answer for LLM review.
Strips HTML and caps at 5000 characters.

## usage.go

### `var ErrBudgetExceeded`

ErrBudgetExceeded is returned when the caller's org has spent its monthly AI budget.

### `const OutcomeOK, OutcomeError, OutcomeQuota, ...`

Usage outcomes.

### `const UnknownFeature`

UnknownFeature is recorded for calls that name no feature.

### `type UsageEvent`

UsageEvent is one LLM call attempt, handed to a UsageSink.

### `type UsageSink`

UsageSink stores usage and enforces the per-org monthly budget.

CheckBudget returns ErrBudgetExceeded when orgID has used up its monthly budget.

Record stores ev; it must not fail the call, so it reports nothing.

### `func WithOrg`

WithOrg attributes LLM calls made with the returned context to orgID, for
usage tracking and the org's monthly budget.

### `func OrgFrom`

OrgFrom returns the org set by WithOrg, or "".

### `type UsageProvider`

UsageProvider wraps an LLMProvider (normally the QuotaProvider) to enforce the
org budget before a call and record every attempt after it.

### `func NewUsageProvider`

NewUsageProvider records calls to sink under provider/model (the configured
names, used when the response does not echo a model).

### `func (UsageProvider) Complete`

Complete checks the org budget, delegates, and records the outcome.

Metering must not take AI down: an unreadable budget fails open.

## usage_test.go

### `func TestUsageProviderBudget`

A spent org budget stops the call before the provider, trips the request (so HTTP answers 429)
and is recorded as a budget hit.

### `func TestUsageProviderOutcomes`

Success records the model and tokens the provider reported; a failure and a quota rejection keep their own outcomes.

### `func TestUsageProviderFailsOpen`

A budget lookup that fails must not take AI down.
