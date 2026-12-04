# frontend/app/(app)/settings/_components

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## settings-nav.tsx

### `export function SettingsMobileNav({ groups = SETTINGS_NAV }: { groups?: NavGroup[] }) {`

Mobile: scrollable segmented control — hidden on lg+

### `if (items.length <= 1) return null`

A nav with a single destination is pure chrome — both variants hide it.

### `export function SettingsDesktopNav({ groups = SETTINGS_NAV }: { groups?: NavGroup[] }) {`

Desktop: sticky left sidebar — hidden below lg
