# frontend/components/ui

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## badge.tsx

### `outline: "text-foreground",`

outline = neutral chrome so callers can layer a semantic badge-* class

## dropdown-menu.tsx

### `return (`

Portaled: the parent menu is overflow-hidden and would clip an inline submenu.

### `"z-dropdown min-w-32 overflow-hidden rounded-md border border-border bg-popover p-1 tex...`

Radix focuses the container on open; the items show focus, so the global ring would box the whole menu.

## form-input-field.tsx

### `hideLabel?: boolean;`

Keep the label for screen readers only (the field is named by the layout around it).

## form-switch-field.tsx

### `export function FormSwitchField<TValues extends FieldValues>({`

A boolean toggle row — label + helper text on the left, switch on the right.

## form.tsx

### `const Form = FormProvider;`

Thin react-hook-form ↔ shadcn binding. FormField wires a field to RHF's
Controller and exposes id + error wiring (aria-describedby, aria-invalid)
to its children via context, so FormLabel/FormControl/FormMessage need no props.

## password-input.tsx

### `function PasswordInput({`

Password field with a reveal toggle. The toggle is tabIndex=-1 so keyboard
users tab straight from the field to the submit button; it stays reachable
via pointer and carries an aria-label + aria-pressed for assistive tech.

## responsive-table.tsx

### `function labelCells(root: HTMLElement) {`

Copies each column's header text into its body cells' `data-label` (read by `.table-cards` CSS).

### `if (row.cells.length !== headers.length) continue;`

colSpan empty-states / expanded detail rows don't line up with headers — leave them full-width.

### `const attach = (root: HTMLDivElement | null) => {`

Ref callback with cleanup (React 19): label once, then relabel when client tables
swap rows (filters, pagination). Setting data-label is an attribute mutation, and
only childList is observed, so this can't loop.
Module-level so its identity is stable and React doesn't re-attach every render.

### `export function ResponsiveTable({ className, children }: ResponsiveTableProps) {`

Wrapper for list-style `<table>`s: a normal scrolling table on sm+, and below sm
every row becomes a stacked card with each cell labelled by its column header
(see `.table-cards` in globals.css) — no horizontal scroll. Callers write a plain table.

Not for matrix/grid tables (habit grid, heatmaps, dynamic SQL results) — rows there
aren't records, so keep plain `.table-responsive` scrolling.

## sonner.tsx

### `export function Toaster(props: ToasterProps) {`

App toast surface. Mounted once in app/layout.tsx.
Reads the active theme from next-themes so toasts match light/dark.
All success/error feedback goes through `toast()` from sonner — never alert().

## tag-input.tsx

### `id?: string;`

Set by <FormControl>: id for the label, error state and message link.

### `export function TagInput({`

Chip-style multi-value text input: Enter or "," commits the current draft
as a tag, Backspace on an empty draft pops the last tag. No dedicated
tag-chip primitive existed in components/ui/ before this — everything else
here (Input, Badge) is single-value, so this composes both rather than
growing either one to cover a second shape.
