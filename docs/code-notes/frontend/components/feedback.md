# frontend/components/feedback

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## course-completion-prompt.tsx

### `export function CourseCompletionPrompt({ courseId }: CourseCompletionPromptProps) {`

Course completion reuses the existing ReviewForm (writes course_reviews,
which already feeds the catalog/detail rating aggregate) rather than the
generic FeedbackPrompt star widget. This wrapper adds the one-time Skip
affordance and mirrors the chosen rating into the feedback table so
getMyFeedback('course', courseId) stops returning null after either path.
