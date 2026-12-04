# frontend/app/(app)/assessments/[id]/take

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function saveAnswerAction(`

saveAnswerAction persists a draft answer mid-attempt. Fire-and-forget from the
client; failures surface only as a non-blocking toast. Pass transcript for
subjective questions instead of (or alongside) answer.

### `export async function recordEventAction(`

recordEventAction reports a proctoring signal. Returns auto_submitted=true when
the server force-submitted the attempt due to a breached threshold.

### `export async function submitAttemptAction(attemptId: string, sessionToken: string): Pro...`

submitAttemptAction grades and finalizes the attempt.

### `export async function runCodeAction(`

runCodeAction executes the student's current code against a coding question's
visible sample test cases only — never hidden cases, never affects grading.
Grading still happens exclusively through submitAttemptAction.

## page.tsx

### `export default async function TakeAssessmentPage({ params }: PageProps) {`

Server component: starts (or resumes) the attempt server-side so the question
payload — already stripped of answer keys — never round-trips through client
state before render. Finished attempts redirect straight to the result page.
