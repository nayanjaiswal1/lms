# frontend/components/interview-exp

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## add-qna-form.tsx

### `type QnaTarget = { type: "post"; id: string } | { type: "entry"; id: string };`

A discriminated union so the branch below is exhaustively typed — no
non-null assertion needed to pick which action to call.

## comment-node.tsx

### `const INDENT_CLASS = ["ml-0", "ml-3", "ml-6", "ml-9", "ml-12", "ml-14", "ml-16"];`

Nesting is unlimited in the data model, but indentation is capped at 6
levels so a very deep thread doesn't push content off-screen on mobile.

## faq-row.tsx

### `const NEXT_STATUS: Record<FaqStatus, FaqStatus> = {`

Mirrors paths' status cycle exactly (components/paths/path-table-row.tsx)
— same 3 states, same order, same icon/color mapping — just applied to
interview_exp_qna instead of path_items (now path items).

## qna-block.tsx

### `export function QnaBlock({ qna }: QnaBlockProps) {`

Server component — composes client leaves (VoteButtons, CommentNode,
AddCommentForm) but holds no state of its own.
