# frontend/app/register

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `function getFields(body: unknown): Record<string, string> | undefined {`

The backend wraps every field-validation response in the same literal
"validation failed" placeholder — the real reason (e.g. a breached-password
rejection from ValidatePassword) lives in `fields`, keyed by backend field name.

## page.tsx

### `export const dynamic = "force-dynamic";`

The form depends on the live sign-up mode; the image build has no backend to prerender against.

### `if (await getCurrentUser()) redirect(ROUTES.DASHBOARD);`

A signed-in visitor has nothing to register; same rule as /login.

### `<details className="group">`

Invited and allowlisted people still create their account here; the backend decides.

## request-access-actions.ts

### `export async function requestAccessAction(formData: FormData): Promise<ActionResult<{ m...`

Shown on /register while sign-ups are closed. The backend answers the same
for every email, so a success here never says whether an account exists.
