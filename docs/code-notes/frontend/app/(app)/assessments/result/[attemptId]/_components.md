# frontend/app/(app)/assessments/result/[attemptId]/_components

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## post-attempt-prompts.tsx

### `export function PostAttemptPrompts({`

Colocated with the result page (not under components/) because it crosses
the assessments/feedback feature boundary: it shows the experience report
("did anything go wrong with this attempt") first, then the star-rating
feedback prompt ("how would you rate this assessment") — never both
dialogs at once.
