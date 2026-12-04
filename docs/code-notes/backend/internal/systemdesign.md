# backend/internal/systemdesign

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `var domainErrors`

─── shared helpers ───────────────────────────────────────────────────────────

### `func (Handler) ListAttempts`

─── Attempts ─────────────────────────────────────────────────────────────────

ListAttempts handles GET /api/modules/{moduleID}/design/attempts

### `func (Handler) CreateAttempt`

CreateAttempt handles POST /api/modules/{moduleID}/design/attempts

### `func (Handler) GetAttempt`

GetAttempt handles GET /api/modules/{moduleID}/design/attempts/{attemptID}

### `func (Handler) SaveScene`

SaveScene handles PUT /api/modules/{moduleID}/design/attempts/{attemptID}/scene

### `func (Handler) GenerateFeedback`

GenerateFeedback handles POST /api/modules/{moduleID}/design/attempts/{attemptID}/feedback

### `func (Handler) ListChat`

─── Chat ─────────────────────────────────────────────────────────────────────

ListChat handles GET /api/modules/{moduleID}/design/chat

### `func (Handler) SendChatMessage`

SendChatMessage handles POST /api/modules/{moduleID}/design/chat

## models.go

### `type Attempt`

Attempt is one student's whiteboard try at a system-design question
(a course_modules row of type='system_design'). Scene is the full
Excalidraw document (elements + appState) round-tripped verbatim — the
backend never inspects its shape except to extract text for AI feedback.

### `type Scene`

Scene is deliberately typed as opaque JSON on the wire — Excalidraw's
element schema evolves independently of this backend, so the server does
not attempt to model it field-by-field.

### `type AttemptSummary`

AttemptSummary is what the attempt selector needs — no scene payload.

### `type ChatMessage`

ChatMessage is one turn in the per-question "ask clarifying questions" thread.

"user" | "assistant"

### `type Question`

Question is the guidance content a system_design module already carries —
read from course_modules, not a separate table.

### `type SaveSceneRequest`

─── Request / Response ───────────────────────────────────────────────────────

## repo.go

### `func (Repo) ListAttemptSummaries`

─── Attempts ─────────────────────────────────────────────────────────────────

### `func (Repo) NextAttemptNumber`

NextAttemptNumber returns 1 + the highest existing attempt_number for this
module+user (0 if none exist yet).

### `func (Repo) GetAttempt`

GetAttempt returns an attempt scoped to its owner — a moduleID/userID
mismatch (IDOR) or a missing row both surface as ErrNotFound.

### `func (Repo) ListChatMessages`

─── Chat ─────────────────────────────────────────────────────────────────────

## routes.go

### `const PermUse`

PermUse is the permission code gating the system design attempt/chat API and its MCP tools.

### `type Router`

Router wires the systemdesign domain into the main chi router. Service is
exported so mcpconnect can reuse the exact same attempt/scene/feedback/chat
logic for its AI Connector tools instead of a second implementation.

### `func New`

New builds the systemdesign Router with its full dependency graph.
coursesRepo is shared with the courses package (read-only here) so every
endpoint can validate a moduleId is a real, org-scoped system_design
question without a second query path into course_modules.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts system-design endpoints under the caller's
authenticated group, gated on content.system_design — the same permission
code the frontend's nav entry and <AccessGate> already check, enforced
again here since UI gates are UX, not security.

## service.go

### `const maxChatMessageChars, maxChatHistoryTurns, maxSceneTextForModel`

last N messages sent as context, oldest dropped first

### `func (Service) getQuestion`

getQuestion loads the module and confirms it's a system_design question —
every entry point in this service is scoped to one, so this doubles as the
authorization boundary (a chat/attempt can't be created against, say, a
plain notes module by guessing its ID).

### `func (Service) ListAttempts`

─── Attempts ─────────────────────────────────────────────────────────────────

### `func (Service) CreateAttempt`

CreateAttempt starts a fresh, blank-canvas attempt — the "+ New attempt"
action. Earlier attempts (and their feedback) are kept, not overwritten.

### `func (Service) SaveScene`

SaveScene is the autosave path — called on every debounced Excalidraw
onChange, so it stays a single UPDATE with no extra module lookup.

### `func (Service) GenerateFeedback`

GenerateFeedback critiques the candidate's whiteboard against the question's
guidance. The canvas is read as text, not pixels: every Excalidraw text
element's content (labels, sticky notes, the written non-functional-
requirements answer) plus a shape-count summary, in drop order — enough
for the same qualitative critique a mentor skimming the board would give,
without needing image understanding.

Read the attempt (and reject an empty board) before deciding whether the
model is even reachable, so a request that could never have succeeded is
reported for what it actually is instead of as an AI outage.

### `func (Service) ListChat`

─── Chat ─────────────────────────────────────────────────────────────────────

### `func (Service) SendChatMessage`

SendChatMessage appends the student's clarifying question, answers it with
the question's guidance as grounding context plus recent thread history,
and appends the assistant's reply. Returns both messages in send order.

### `func extractSceneText`

─── helpers ─────────────────────────────────────────────────────────────────

extractSceneText pulls every non-empty Excalidraw text element's content,
in the order Excalidraw stores them (creation order), plus a one-line
shape-count summary so the model knows roughly how built-out the diagram
is even though it never sees the geometry.

counted via its container shape below to avoid double text

Container-bound labels (text typed inside a rectangle/ellipse) live on
the container element itself as boundElements — fall back to scanning
every element's own "text" field too, since Excalidraw sets it on
container-bound labels as well as freestanding text elements.

already handled above
