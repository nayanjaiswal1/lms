# frontend/app/(app)/assessments/[id]/review

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `const [data, detail] = await Promise.all([getReviewQueue(), getAssessment(id)]);`

The queue itself is org-wide (not filtered by id), but this route is
reached from within one assessment's edit flow — id is only used here to
label the breadcrumb with that assessment's title, reusing the same
getAssessment() call the surrounding edit/layout.tsx already makes (Next
dedupes identical fetches within one render pass, so this isn't a second
network round trip).
