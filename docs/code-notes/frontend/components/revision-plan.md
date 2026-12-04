# frontend/components/revision-plan

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## generate-revision-plan-button.tsx

### `export function GenerateRevisionPlanButton({ courseId, label }: GenerateRevisionPlanBut...`

Fires the generation request and lets the meta-refresh in
RevisionPlanCard (matching the roadmap generating-state pattern) pick up
the transition to "ready" — no client polling or useEffect needed here.

## revision-plan-card.tsx

### `export function RevisionPlanCard({ courseId, plan }: RevisionPlanCardProps) {`

Shown once a course is fully completed (see courseComplete in the learn
page). Reads the AI-generated ranked weak-topics plan built from the
student's actual knowledge-check accuracy and their own lesson reflections
(see backend/internal/revisionplan) — never a generic "review everything"
list. The "generating" meta-refresh mirrors the exact pattern used by the
roadmap detail page (see components/paths/roadmap-detail.tsx): a plain
<meta http-equiv="refresh"> reloads the server component every 3s while
generating, and stops on its own once status leaves "generating" since the
tag is then simply absent — no client interval or useEffect needed.
