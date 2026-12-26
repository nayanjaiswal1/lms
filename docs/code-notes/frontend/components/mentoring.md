# frontend/components/mentoring

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## issue-certificate-control.tsx

### `export function IssueCertificateControl({ courseId, studentId }: IssueCertificateContro...`

Manual override for a mentor/instructor/admin to award a student's
certificate directly, bypassing the final-test/threshold gates — for
cases the automatic paths don't cover (e.g. offline assessment).

## lifecycle-record-card.tsx

### `export function LifecycleRecordCard({ status, timestamp, children }: LifecycleRecordCar...`

Shared card shell (status badge + timestamp header) for any status-driven
record in a ticket's lifecycle — currently change requests and reports,
same shape either way.

## mentor-directory-card.tsx

### `const skills = [...mentor.skills].sort(`

The filtered-on skill is pulled to the front so the reason a card matched
is always visible, even when it sits past the visible-chip cutoff.

## mentor-directory.tsx

### `chatTicketByMentor: Record<string, string>;`

user_id → assigned ticket id, for mentors the student can already chat with.

### `function topSkills(mentors: MentorDirectoryEntry[]): string[] {`

Most-shared skills first: the chips are a shortcut to the common filters,
the free-text search still reaches every long-tail skill.

## mentor-feedback-section.tsx

### `export function MentorFeedbackSection({`

"Mentee feedback" card — the rating summary is always visible (it's public
aggregate data, same as the sidebar insights card), but the "leave a
review" form only ever renders for a student with real mentorship history
with this mentor. That's UX only: the server independently rejects a
rating from anyone HasBeenMentoredBy doesn't cover (see feedback.Service.Submit),
so hiding the button here is a courtesy, not the actual gate.

## mentor-hero.tsx

### `function LinkedInIcon() {`

lucide-react dropped brand marks — inline SVGs, same pattern as
components/auth/social-login-buttons.tsx's GithubIcon.

### `bookingAction?: React.ReactNode;`

The booking control, injected by the page rather than imported here.
Session booking lives in the `sessions` feature, and a feature-component
may not import another feature's components (eslint-plugin-boundaries) —
taking it as a slot keeps the primary "Book a session" CTA in the hero
where it belongs without opening a cross-feature edge for one button.

### `export function MentorHero({`

The portrait sits on an offset amber plate — the profile's one signature
flourish. A square crop (not the shared circular ProfileAvatar) because the
hero needs a larger, editorial portrait treatment than anywhere else.

## mentor-insights-panel.tsx

### `export function MentorInsightsPanel({`

The "Professional Insights" card — three live-computed stats plus, when the
mentor has enough activity this month to rank, a percentile bar.
percentileRank is 0 (top) to 1 (bottom) from PERCENT_RANK(); omitted
entirely when null rather than showing a meaningless 0%. Page-specific
(not the shared StatCard grid) since only this page uses this compact layout.

## mentor-metadata-card.tsx

### `export function MentorMetadataCard({ lastActiveAt, totalMentorshipHours, joinedAt }: Pr...`

Sidebar "Details" card — last-active is the one field here with no other
home on the page; grouping all three under one heading matches the mockup's split
between "live stats" (insights card above) and "static facts" (this one).

## mentor-profile-actions.tsx

### `if (!ticketId && !canReport && !canVerify) return null`

Nothing to act on: no active ticket, no past mentorship to report on,
and no permission to toggle verification.

## mentor-reviews-list.tsx

### `export function MentorReviewsList({ reviews }: Props) {`

"Recent reviews" card — the first couple are always visible so the page
scans without a click; the rest sit behind a URL-backed toggle. Not
rendered at all without a written review (an empty card isn't worth the space).

## message-mentor-button.tsx

### `export function MessageMentorButton({`

Starts (or resumes) a ticket-independent DM with any mentor — unlike
ticket chat, this works regardless of whether the caller is currently
assigned to this mentor.

## share-profile-button.tsx

### `}`

User cancelled the native share sheet — not an error.
