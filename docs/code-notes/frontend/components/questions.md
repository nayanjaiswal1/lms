# frontend/components/questions

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## bits.tsx

### `function askClaudePrompt`

A prompt the student pastes into Claude; the MindForge connector does the rest.

### `function StatusBadge`

Questions have no status of their own: the badge shows the linked knowledge point's status.

## question-controls.tsx

### `export function PracticeForm`

One form, two paths. "Grade with AI" posts to /grade (needs practice_ai); the self-rating buttons post a score to /attempts, which works without AI and with an empty answer. Either way the attempt is recorded on the knowledge point and reschedules its review.

## concept-questions.tsx

### `export async function ConceptQuestions`

The notebook concept page lists the questions saved on that concept, so notes and questions sit on one page.
