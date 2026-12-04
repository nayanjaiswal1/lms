# frontend/components/workspace/bugs

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## bug-triage-queue.tsx

### `export function BugTriageQueue({ workspaceId, bugs, members }: BugTriageQueueProps) {`

Untriaged (severity === null) bugs, oldest first — the "queue" the
contract asks for. Once triaged a bug always has a severity, so the row
simply drops out on the next server fetch (revalidatePath in
triageBugAction); we also remove it optimistically here.

## triage-dialog.tsx

### `export function TriageDialog({ workspaceId, bug, members, open, onOpenChange, onTriaged...`

One dialog for all three TriageBugRequest decisions — the field set
(duplicate target / reason / severity+owner+parent) is decision-specific,
not a single fixed form, so it's driven off `decision` rather than reusing
CreateItemDialog's shape wholesale.
