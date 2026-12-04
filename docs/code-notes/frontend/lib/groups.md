# frontend/lib/groups

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## group-tabs.ts

### `attached?: boolean;`

Chat is open to anyone attached to the group (any access level but
"none"), or to staff holding the moderation code.

### `const TAB_RULES: readonly TabRule[] = [`

Order is the order shown. A tab appears only when its feature flag is on and
the viewer holds its code, mirroring the backend route gates.

### `export function canOpenProjects(perms: ReadonlySet<string>, features: readonly string[]...`

Whether the Projects half of the Groups area is open to this viewer; the
switcher on /groups and the Projects pages share this one rule.
