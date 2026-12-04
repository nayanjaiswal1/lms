# frontend/app/(app)/interview-exp

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## layout.tsx

### `export default function InterviewExpLayout({ children }: { children: React.ReactNode }) {`

Exists only so server actions can `revalidatePath(ROUTES.INTERVIEW_EXP, "layout")`
and refresh whichever /interview-exp/[id] page is currently mounted, not just the list.
