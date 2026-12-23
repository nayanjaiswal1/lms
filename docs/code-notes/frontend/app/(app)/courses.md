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

One catalog for everyone (components/courses/catalog-page.tsx); signed-out visitors get the guest catalog. /courses/browse and /courses/v2 were duplicates and now redirect here permanently (next.config.ts).

## [slug]/not-enrolled-notice.tsx

### `export function NotEnrolledNotice({ course, feature }: NotEnrolledNoticeProps) {`

The revision, FAQ, reviews and final-test pages render this for a signed-in viewer who is not enrolled, in place of a silent redirect to the course page: it says why the page is closed and offers enrolment (free) or checkout (paid) right there.
