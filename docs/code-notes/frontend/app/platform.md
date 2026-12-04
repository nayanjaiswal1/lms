# frontend/app/platform

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `const rupees = (paise: number) => formatMoney(paise, "INR", "en-IN");`

the backend fields are explicitly paise

### `export default async function PlatformOverviewPage() {`

The layout already guards the console (requirePlatformStaff); the API re-checks the role.
