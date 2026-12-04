# frontend/app/forgot-password

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `if (!result.ok) {`

The backend always returns 200 with a generic message regardless of
whether the email exists, to avoid leaking account existence — the only
failure worth surfacing here is a genuine network/config error.

## page.tsx

### `export const dynamic = "force-dynamic";`

The captcha setting is read from the live backend; the image build has none to prerender against.
