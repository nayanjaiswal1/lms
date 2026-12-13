# backend/internal/clienterrors

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `package`

Package clienterrors receives browser-side crash reports from the Next.js
error boundaries. Reports are written as one structured JSON log line (the
cluster's Alloy/Loki pipeline collects stdout) and raise a deduplicated,
globally capped alert to platform admins. Payloads are scrubbed of
identifiers before they are logged.

### `const MaxBodyBytes, maxMessage, maxStack, ...`

MaxBodyBytes bounds a report; the router applies it before decoding.

AlertType is the notification type of the ops alert.

alertRule is the ops_alert_rules key; absent a row it uses the '*' default.

alertsPerHour caps alerts across all fingerprints, so a flood of distinct
errors (or crafted payloads) cannot fill admins' inboxes.

### `type Report`

Report is the request body. Only these fields are accepted.

### `type Alerter`

Alerter raises the ops alert (implemented by *opsalert.Service).

### `type Allower`

Allower is the shared sliding-window limiter (implemented by *ratelimit.Limiter).

### `type Handler`

Handler serves POST /api/client-errors.

### `func NewHandler`

NewHandler builds the handler. Reports always go to a JSON logger on stdout,
whatever format the rest of the process logs in, so Loki can parse the fields.

### `var emailRe, secretRe, queryRe, ...`

Long opaque runs: JWTs, API keys, session ids, hex/base64 blobs.

Anything after "?" up to whitespace/quote: query strings in URLs.

### `func describeReactErrors`

Production React throws "Minified React error #N; visit https://react.dev/errors/N ...", so every browser-error
alert sent staff to React's decoder page. Clean rewrites that sentence to "React error #N (meaning)" for the
codes this app actually hits (reactErrorMeaning) and to "React error #N" otherwise, so the alert reads on its own
and carries no outside link. Add a code to the map when a new one shows up in alerts.

### `func Scrub`

Scrub removes e-mail addresses, query strings, UUIDs and long opaque tokens
from free text, then cuts it to max runes.

### `func scrubRoute`

scrubRoute keeps only the path of a route and replaces id-like segments, so
/courses/<uuid>/lessons/42 groups as /courses/:id/lessons/:id.

### `func Clean`

Clean validates and scrubs r. ok is false when the report has no message.

### `func (Report) Fingerprint`

Fingerprint groups equal errors for alert dedupe: same route and message.

### `func (Handler) Submit`

Submit handles POST /api/client-errors. It is public (errors happen signed
out too); the router rate-limits it per client IP and caps the body.

### `func (Handler) alert`

alert never fails the request: the report is already logged.
