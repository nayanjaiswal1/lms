# frontend/app/platform

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## Active counts

Three numbers, three definitions, each labelled as such (issue #794: 9 vs 15):
- `/platform` "Active users": every user with `last_active_at` in the window, any role, any org.
- `/platform/orgs/[id]` "Active learners (learner role, 30 days)": active members of that org with the learner role.
- `/platform/lab-economics` "lab learners": distinct users who started a non-test lab session in the window.

## page.tsx

### `const rupees = (paise: number) => formatMoney(paise, "INR", "en-IN");`

the backend fields are explicitly paise

### `export default async function PlatformOverviewPage() {`

The layout already guards the console (requirePlatformStaff); the API re-checks the role.
