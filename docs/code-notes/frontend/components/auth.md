# frontend/components/auth

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## auth-brand-panel.tsx

### `const HIGHLIGHTS = [`

Marketing rail shown beside the form on lg+ screens. Static content, so it
stays a server component. The data drives the list — no JSX duplication.

### `<BrandMark` (watermark)

Decorative flask, icon only — sits behind the positioned content below.

## auth-page-shell.tsx

### `function copyrightYear(): number {`

Outside the component so the render stays pure (react-hooks/purity).

### `footerExtra?: ReactNode;`

Optional extra line grouped tightly with the alternate prompt below the
form (e.g. login's "Just exploring? Try demo") — kept in one footer
group so related links don't float apart at the shell's section gap.

## login-form.tsx

### `const signingUp = oauthError === "age_required";`

The backend refused to create an account for a provider login that carried no
18+ declaration. The login page then shows the same checkbox as /register and
locks the providers until it is ticked, so the sign-up can finish here. The
label also links the Terms and Privacy Policy, because the backend records both
as accepted (`legal_acceptances`) when it creates the social account.

### `adding?: boolean;`

Adding another account to a signed-in browser: providers must show their account chooser.

### `const [socialPending, setSocialPending] = useState(false);`

Set the instant a provider link is followed — the OAuth redirect takes
over the page shortly after, but until it does every other control
(submit, the other provider, the fields) should be locked too.

### `values: state.email === undefined ? undefined : { email: state.email, password: "" },`

After a failed sign-in the server action returns the email: the form keeps it, clears the password and drops
the field errors, so only the server's message shows (QA #610).

### `name="email"`

"webauthn" alongside the normal token turns on conditional UI —
the browser lists matching passkeys in this field's own
autofill dropdown (see components/auth/passkey-autofill.tsx).

## passkey-autofill.tsx

### `export function PasskeyAutofill({ next }: PasskeyAutofillProps) {`

Conditional UI (WebAuthn "autofill-assisted" passkeys): the browser lists
matching passkeys directly inside the email field's own autofill dropdown
the moment the user focuses it — no separate button, matching the flow at
accounts.google.com. Requires the email input to carry
autoComplete="email webauthn" (see login-form.tsx).
This is a documented exception to the no-useEffect rule: starting an
abortable navigator.credentials.get({mediation: "conditional"}) call once
on mount, with cleanup on unmount, is exactly the "subscribe to an external
system" case useEffect exists for — there is no server-component, use(), or
URL-state equivalent for an imperative, cancelable browser credential API.

### `if (err instanceof Error && (err.name === "AbortError" || err.name === "NotAllowedError...`

AbortError fires on unmount/navigation (or a second conditional request superseding this one) and NotAllowedError when the
person dismisses the prompt: both expected, not failures to report.

### `if (err instanceof Error && (err.name === "SecurityError" || err.name === "NotSupportedError")) {`

NotSupportedError: the browser has no passkey autofill. A message here once covered the Sign in button and took its click.

SecurityError: this address is not the configured passkey domain. The user did not ask
for this sign-in, so leave a diagnostic and let them sign in another way.

## register-form.tsx

### `<FormCheckboxField`

One declaration covers both paths: it unlocks the providers and is sent with the email signup.

## request-access-form.tsx

### `export function RequestAccessForm({ captchaSiteKey }: { captchaSiteKey: string }) {`

While sign-ups are closed, a visitor without an invite asks for one here;
a platform admin reviews it at /platform/access-requests.

## social-login-buttons.tsx

### `ageDeclared?: boolean;`

The 18+ declaration, owned by the form. `false` locks the providers until it
is ticked, `true` sends it along so the backend may create the account. The
register page always passes it; the login page passes it only after the
backend bounced a first-time provider login with `age_required`, otherwise
omits it, so a provider can only sign into an existing account.

### `adding?: boolean;`

Adding another account while signed in: the backend asks the provider to show its account chooser.

### `onProviderSelect?: () => void;`

Fired the instant a provider link is followed, so the caller can lock
the rest of the form (email/password submit, the other provider button)
for the moment before the full-page OAuth redirect takes over — an <a>
has no native "disabled" behavior, so without this a second click can
fire before navigation unloads the page.

### `function GoogleIcon() {`

GoogleIcon — minimal inline SVG matching Google brand guidelines.

### `const query = new URLSearchParams();`

Same-origin /api/... hrefs ride next.config.ts's rewrites() proxy to the
backend — a cross-site NEXT_PUBLIC_API_URL link would drop the auth
cookie (SameSite=Lax). NEXT_PUBLIC_API_URL is intentionally empty in the
Caddy same-origin setup (see frontend/.env.local) — that is not
"unconfigured," so it must not gate these buttons. Whether a provider is
actually usable depends on whether the backend has that provider's OAuth
app credentials, which these two flags mirror (the client ID itself isn't
secret — it rides in the redirect URL — but a plain enabled/disabled flag
avoids keeping a duplicate copy of the ID in sync between backend/.env
and here).

### Locked provider links

Providers that are not configured are not rendered. A shown one is locked only until the age box is ticked.

<a> ignores the "disabled" attribute and the disabled: Tailwind variant
(it only matches real form controls), so locking a provider link takes
pointer-events-none + aria-disabled + a click guard, not just a prop.

## turnstile-widget.tsx

### `export function TurnstileWidget({ siteKey }: { siteKey: string }) {`

Cloudflare Turnstile via explicit rendering: it injects a hidden
`cf-turnstile-response` input into the enclosing <form>. Implicit rendering only
scans when the script first loads, so a form reached by client-side navigation
would get no widget; onReady also fires on every later mount.
Renders nothing when siteKey is empty (the backend has the CAPTCHA off). Next.js stamps the
request's CSP nonce on <Script>, and 'strict-dynamic' trusts what it loads.

### `export function takeCaptchaToken(target: EventTarget | undefined): string {`

Reads the solved token off the submitted form, then resets the widget:
a Turnstile token is single-use, so every submit (even a failed one) needs
a fresh challenge.
