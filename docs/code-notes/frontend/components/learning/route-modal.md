# frontend/components/learning/route-modal

## route-modal.tsx

### `export function RouteModal(`

The dialog shell for intercepted routes (Overview, Revision): opens on mount and closing calls `router.back()`, so the URL and the back button stay in step with the modal. The header stays fixed and the body scrolls inside the dialog (90dvh at `sm`+).
