# frontend/app/(app)/courses

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function runSnippetAction(`

Runs a standalone lesson code snippet through the backend Piston executor.
No lab session involved — see POST /api/labs/run.

### `function revalidateEnrollmentViews() {`

Enrollment changes show on the course page, My Courses, the dashboard and Learn hub.

### `export async function archiveCourseAction(courseId: string, archived: boolean): Promise...`

Hides (or restores) an enrolled course from My Courses; access and progress stay.

### `export async function unenrollCourseAction(courseId: string): Promise<ActionResult> {`

Leaves a free course and deletes the learner's progress; the server rejects paid courses with 409.

## loading.tsx

### `export default function CoursesLoading() {`

Mirrors My Courses: page header with actions, filter row, then the card grid.

## page.tsx

### `export default function CoursesPage({ searchParams }: { searchParams: SearchParams }) {`

Instructors/admins manage the full catalog here. Students see only their
enrolled courses, with a way out to the catalog; none enrolled -> straight
to the catalog.

### `const matched = filterAndSortCourses(`

Default order is last activity; an explicit ?sort= switches to course ordering.
