# frontend/lib/revision-plan

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function generateRevisionPlanAction(courseID: string): Promise<ActionResul...`

Kicks off (or restarts, if a previous attempt failed) async AI generation
of the caller's revision plan for a completed course. The backend rejects
with 422 if the course isn't fully completed yet — see
backend/internal/revisionplan.ErrCourseNotComplete.
