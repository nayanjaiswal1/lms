# frontend/components/interview

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## interview-hub-tabs.tsx

### `export async function InterviewHubTabs() {`

Server wrapper: shows the tabs the caller's permission codes and features allow.

## interview-tabs.tsx

### `allowed: ReadonlyArray<(typeof TABS)[number]["key"]>;`

Tabs the learner may open; with fewer than two there is nothing to switch.

### `export function InterviewTabs({ allowed }: InterviewTabsProps) {`

One Interview hub over two routes: mock-interview plans and shared experiences.
