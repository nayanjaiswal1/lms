# frontend/components/bundles

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## bundle-course-picker.tsx

### `export function BundleCoursePicker({ value, onChange, courses }: BundleCoursePickerProp...`

Ordered course list for a bundle: pick to add, arrows to reorder, X to remove.

## bundle-editor.tsx

### `const BundleSchema = z.object({`

Mirrors the backend limits in handler_bundles.go.

### `courses: PickableCourse[];`

null = creating a new bundle

### `const pickable = [...courses];`

Courses already in the bundle stay nameable even when the picker's
source (published + own drafts) doesn't include them.

## bundle-enroll-button.tsx

### `export function BundleEnrollButton({ bundleID, slug, paidCourseTitles }: BundleEnrollBu...`

Enrolls in every free course of the bundle at once. Paid courses can't be
granted here, so the toast names them for the student to buy one by one.

## bundle-grid.tsx

### `export function BundleGridSkeleton() {`

Bundles strip on /courses. Instructors see drafts too so they can find
what they're still building; renders nothing when there are no bundles.
