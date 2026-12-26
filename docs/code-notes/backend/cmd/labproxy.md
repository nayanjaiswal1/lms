# backend/cmd/labproxy

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## errors.go

### `func writeJSONError`

writeJSONError writes a {"error": message} JSON envelope with the given
status — the same shape the main API's httputil.WriteError produces, so
labproxy clients see one consistent error contract. Kept local rather than
importing kit/httputil because this binary is deliberately free of the
main backend's dependency graph (see NewProxyHandler's doc comment).

## host.go

### `func splitPreviewHost`

splitPreviewHost parses a preview subdomain of the form
"p<port>-<sessionID>.<suffix>" — e.g.
"p3000-9f1c2a44-3e7b-4a91-b0d2-8c5e17ad9f10.labs.domain" with
suffix="labs.domain" — into its port and session ID. suffix is
LABPROXY_PREVIEW_DOMAIN; the caller lowercases nothing for it, so pass it
as configured (this function lowercases both sides before comparing).

ok is false for anything that isn't exactly one label ahead of suffix —
including a host with an extra label (e.g. "8080.uuid.suffix", which is
two labels: "8080" and "uuid") — because a single wildcard cert
("*.suffix") can only ever cover one dynamic label; see Caddyfile and
k8s/base/gateway.yaml.

## ide_path.go

### `const idePathCookiePrefix`

idePathCookiePrefix names the per-session cookie that carries the preview
token for path-mode IDE requests (ServeIDEPath).

### `func (ProxyHandler) ServeIDEPath`

ServeIDEPath serves the browser IDE (and only the IDE) on the main origin:
/ide/{sessionID}/{port}/{path...}. It exists for deployments with no
wildcard DNS/TLS (e.g. a Tailscale hostname), where the per-port preview
subdomain of ServePreview cannot resolve. openvscode-server uses relative
URLs, so it works under this prefix.

Auth: a "t" query token (entry URL and cookie-refresh) is validated and
stored in an HttpOnly cookie; later requests (assets, WebSocket) use the
cookie. Ports other than the session's ide_port are rejected: arbitrary
previewed apps must keep their isolated subdomain origin.

Disabled unless LABPROXY_IDE_PATH_MODE is set (see ProxyHandler.idePathMode):
the IDE port serves content a student's container can control, and here it
shares the app origin.

The web-worker extension-host iframe refuses to boot unless it runs on a
dedicated hostname (webEndpointUrlTemplate), which path mode cannot give
it, and a half-booted one blanks the workbench. Without it the IDE falls
back to its in-page host, which works.

Browser-visible base of this IDE; the edge strips only the public prefix
(LABPROXY_PUBLIC_PATH_PREFIX, e.g. "/lab-ws"), so labproxy sees /ide/...

### `func (ProxyHandler) proxyIDE`

proxyIDE reverse-proxies one request to openvscode-server. Unlike
proxyPreview it keeps the browser's Host (openvscode derives its remote
authority from it) and rewrites the workbench HTML so absolute asset paths
and serverBasePath carry base — openvscode itself believes it is at "/".

body is rewritten below

_VSCODE_FILE_ROOT

### `func allowRewrittenInlineScripts`

allowRewrittenInlineScripts adds the sha256 of every inline <script> that
carries base (i.e. was rewritten above) to the CSP script-src: openvscode
pins its inline scripts by hash, so the edited one is otherwise blocked and
_VSCODE_FILE_ROOT never gets set.

## ide_path_test.go

### `func TestAllowRewrittenInlineScripts`

old + exactly one new (only the rewritten script)

## limits.go

### `const wsReadLimitBytes, maxConnsPerUser`

wsReadLimitBytes caps a single WebSocket message in either direction
(audit M-21). Terminal keystrokes and ttyd frames are far smaller.

maxConnsPerUser bounds concurrent terminal relays per user across all
proxy replicas (audit M-21).

### `func parseAllowedOrigins`

parseAllowedOrigins splits a comma-separated origin list, dropping blanks
and trailing slashes.

### `func originAllowed`

originAllowed implements the upgrader's CheckOrigin (audit M-19). A request
with no Origin header is a non-browser client and is allowed (the signed
session token still gates it); a browser Origin must be on the allowlist,
so an empty allowlist rejects every browser origin (fail closed).

### `const connLeaseTTL`

connLeaseTTL bounds how long a crashed replica can hold terminal slots; live
relays renew their lease every connLeaseTTL/3.

### `type connLimiter`

connLimiter caps live terminal relays per user across ALL labproxy replicas
via the shared Redis semaphore (leases lapse if a replica dies).

### `func (connLimiter) acquire`

acquire reserves a slot for userID. A nil lease with nil error means the cap
is reached; callers must Release a non-nil lease.

## limits_test.go

### `func TestConnLimiter`

Two limiters model two replicas sharing one cap.

## main.go

### `const minLabTokenSecretBytes`

minLabTokenSecretBytes matches the backend's requireSecret floor.

### `func main`

Path-mode IDE shares the app origin; enable only on hosts with no
wildcard preview DNS (dev boxes), never alongside real preview subdomains.

No ReadTimeout/WriteTimeout: they would cut the terminal WebSocket relay.

### `func fatal`

fatal logs and exits non-zero; used for startup and listener failures.

### `func newRootHandler`

newRootHandler sends preview-subdomain Hosts to the preview handlers and every
other Host to the ordinary mux.

Live app preview entry point: validates the token and 302s to the
preview subdomain (see preview.go's ServePreview doc comment). Once
there, every request is dispatched by the host-based router below —
this mux never sees them.

Path-mode IDE for hosts without wildcard preview DNS (see ide_path.go).

The ws-token rides in /preview/<token>/... — never leak it via Referer.

### `func drain`

drain refuses new requests, waits up to 90s for live relays, then shuts down srv.

## preview.go

### `const ttydPort`

ttydPort is the container port labproxy's terminal path already owns; the
preview proxy must never route HTTP traffic to it.

### `func splitEntryPort`

splitEntryPort peeks at the path remainder after the token segment in the
one-shot /preview/{token}/{port}/{path} entry URL: an all-digits first
segment is the frontend's explicit container port (use-lab-preview.ts only
ever sends one for multi-port labs), anything else is passed straight
through as the initial path to hand off as ServePreviewAuth's "next".

ServePreview redirects to a preview subdomain exactly once per token, and
every request after that — including the app's own relative-link
navigation — resolves directly against the subdomain via host-based
routing (ServePreviewPassthrough in preview_host.go) and never re-enters
this function, so an all-digits app path segment is not misread as a port.

### `func validPreviewPort`

validPreviewPort reports whether an explicitly requested port may be
proxied to: any real TCP port except ttyd's.

### `func (ProxyHandler) previewTarget`

previewTarget validates a preview token and resolves the container URL the
request must be proxied to. reqPort > 0 selects an explicit container port
(validated here); reqPort == 0 falls back to the lab's configured
preview_port. wantSessionID, when non-empty, must equal the token's own
claims.SessionID or the request is rejected with 403 — this is the guard
that stops a token minted for one session being replayed against a
different session's preview subdomain (see preview_host.go). Pass ""
to skip that check (used only by ServePreview, before any subdomain host
exists to compare against).

Returns a non-nil *url.URL and the resolved port + session ID on success;
otherwise a zero URL, the HTTP status, and message the caller should write.

idePort is the pinned variant's IDE port (lab kinds only; 0 otherwise).

IDOR guard: token's user_id must match the session's owner.

Resuming a paused container is the main API's job (labs.Service.
MintWSToken, done before this token was ever handed out) — see
proxy.go's ServeHTTP for the same reasoning. A still-paused session
here means the token is stale; the client re-mints (use-lab-preview.ts
always fetches a fresh token before setting the iframe src) rather than
this process attempting a resume it has no credentials to perform.

container_host is "{containerID12}:7681" (the ttyd port) — same
container, different port for the app.

Every live, authenticated preview request — HTTP passthrough and the
initial WebSocket upgrade alike, since both resolve through here
(ServePreviewPassthrough / ServePreviewAuth in preview_host.go) —
counts as activity, debounced the same as the terminal relay's own
heartbeat. See heartbeatPreview's doc comment (proxy.go).

The IDE connection token is injected server-side, on the session's own
ide_port only — the browser never sees it (see proxyPreview).

### `const maxWrappedJSONBytes`

maxWrappedJSONBytes caps how much of a JSON document response is inlined
into the wrapper page; larger bodies are truncated with a marker.

### `func shouldWrapJSONDocument`

shouldWrapJSONDocument reports whether a proxied response is a JSON
document being loaded as the preview iframe's page. Chrome cannot display
raw JSON in a subframe — its JSON viewer is top-level only, so it falls
back to a file download, which the sandboxed iframe blocks with "This
content is blocked". isDocRoot is true only when the proxied request path
is exactly "/" — the preview subdomain's document root, which is what the
frontend's iframe always navigates to first (use-lab-preview.ts never
appends a path) — so the app's own fetch/XHR responses (ServePreviewPassthrough
requests to any other path) are never rewritten. Sec-Fetch-Dest can't be
the signal here: Chrome omits fetch metadata on plain-http origins like the
dev proxy.

### `func (ProxyHandler) proxyPreview`

proxyPreview reverse-proxies one request to the container's app port.
httputil.ReverseProxy passes WebSocket upgrades through (Vite HMR).
When isDocRoot is set (the iframe's document URL), JSON responses are
wrapped in a minimal HTML page so API labs show their response in the
preview pane instead of Chrome's blocked-download message, and the
response is marked no-store so a pre-wrap cache entry can't stick.

The App tab frames this preview origin from the platform
origin; frameworks default to X-Frame-Options: DENY/SAMEORIGIN
(Django, Helmet, ...) which blanks the iframe. Access is already
gated by the host-only preview cookie.

### `func stripSetCookieDomain`

stripSetCookieDomain removes the Domain attribute from every upstream
Set-Cookie header before it reaches the browser. Preview subdomains and the
main app now share a registrable domain (LABPROXY_PREVIEW_DOMAIN is
documented as a subdomain of DOMAIN, e.g. labs.<DOMAIN>, so SameSite=Lax
still works for the ServePreview→ServePreviewAuth redirect) — which also
means a malicious previewed app could otherwise set a cookie with
Domain=<DOMAIN> and have it ride along to the real app on every request.
Stripping Domain forces every upstream cookie host-only to the preview
subdomain that set it, same as previewTokenCookieName's own __Host- cookie.

name=value always kept

### `func rewriteSetCookies`

rewriteSetCookies replaces every upstream Set-Cookie header value with
rewrite(value), preserving order. Headers are left untouched when none exist.

### `func (ProxyHandler) ServePreview`

ServePreview handles /preview/{token}/{port}/{path...} — the frontend
iframe's one-shot entry URL (use-lab-preview.ts). It validates the token,
resolves the preview port (explicit segment, or the lab's configured
preview_port when the segment is omitted — see splitEntryPort and
previewTarget), and redirects the browser to that port+session's preview
subdomain, where ServePreviewAuth (preview_host.go) completes the
handshake. This replaces the old single-origin design where this handler
both authenticated *and* served the document; now it only ever issues one
redirect per token, and never proxies anything itself.

wantSessionID is "" here — there is no subdomain host yet to compare
the token's session against; that check happens in ServePreviewAuth
once the browser lands on the subdomain this redirect points to.

Caddy/Traefik terminate the public TLS connection and proxy to
labproxy over plain HTTP internally, so r.TLS is never set here even
in prod — X-Forwarded-Proto (set by both automatically) is the real
signal. Dev's Caddyfile.dev has no TLS at all (LABPROXY_PREVIEW_DOMAIN
=localhost, plain :80), so it never sends "https"; prod always does.

### `const vscodeTokenCookie, vscodeTokenQuery`

vscodeTokenCookie and vscodeTokenQuery are openvscode-server's
connection-token cookie and query parameter names.

### `func injectIDEToken`

injectIDEToken authenticates an outgoing request to the IDE port with the
derived connection token as the vscode-tkn cookie, and as the tkn query
parameter on WebSocket upgrades. The query is never sent on plain HTTP:
openvscode answers any request carrying tkn with a 302 to the same path, so
injecting it everywhere makes the IDE document redirect to itself forever.
Any client-supplied value is overwritten, so a student cannot pick their own
token.

### `func adaptIDEResponse`

adaptIDEResponse prepares an IDE response for the browser. It removes the
connection token from a redirect Location so it never lands in the address
bar or history. The vscode-tkn Set-Cookie is kept on purpose: the VS Code web
client reads that cookie to authenticate its workbench WebSocket, and the
student can already read the same token in their own container; it is
host-only to this session's preview origin. When the preview origin is
cross-site to the app (local dev) the cookie is re-issued SameSite=None,
because browsers refuse to store a Lax cookie set from a cross-site iframe.

### `func noneSameSite`

noneSameSite replaces any SameSite attribute of a Set-Cookie value with
SameSite=None; Secure.

## preview_host.go

### `const previewRefreshOKPath`

previewRefreshOKPath is the silent cookie-refresh landing path.

### `const previewTokenCookieName`

previewTokenCookieName is the __Host-prefixed, per-origin cookie that
carries the preview token once a browser has completed the handshake on a
preview subdomain (see ServePreviewAuth). __Host- is browser-enforced:
Secure, Path=/, and no Domain attribute — so it is genuinely host-only to
one "p{port}-{sessionID}.{previewDomain}" origin. Two ports (or two
sessions) previewed simultaneously are two distinct origins with two
independent cookies — this is the fix for the old design's single shared
port cookie, which could only resolve one port's absolute-path assets at a
time (ponytail: "upgrade: subdomain-per-port routing").

### `const localPreviewDomain`

localPreviewDomain is the dev preview domain. "localhost" has no registrable
domain, so p<port>-<session>.localhost is always cross-site to the app origin
and the iframe would never receive a SameSite=Lax cookie.

### `func previewCookieSameSite`

previewCookieSameSite is Lax everywhere a preview shares a registrable domain
with the app (production); only the local dev origin needs None.

### `func (ProxyHandler) ServePreviewAuth`

ServePreviewAuth is the preview subdomain's one-time handshake:
GET /__mf/preview-auth?t={token}&next={path}, reached only via ServePreview's
redirect. It re-validates the token and requires the token's own session
(claims.SessionID) to equal *this subdomain's* embedded session ID — the
mismatch check lives inside previewTarget — which is exactly what stops a
token minted for session A being used to mint a cookie on session B's
preview host: without this check, hitting
https://pX-B.<domain>/__mf/preview-auth?t=<session-A-token> would happily
set session A's token as B's cookie. On success it sets the per-origin
cookie and redirects to next.

Session cookie on purpose: the token inside expires on its own
(5-minute JWT); the frontend re-mints and reloads the iframe with
a fresh token, which re-runs this whole handshake and re-sets this
cookie. Secure:true plus the __Host- name prefix requires a secure
context — browsers treat http://localhost and http://*.localhost
as secure contexts regardless of scheme, so this also works
unmodified against dev's Caddyfile.dev (*.localhost, plain :80).
No Domain attribute (the __Host- prefix forbids one) is what makes
this cookie host-only to this one preview origin.

A previewed app's page could try to leak its full preview URL (which
embeds the session token in ServePreviewAuth's query string a moment
ago, and always embeds the raw session ID in the Host) via the
Referer header on outbound links/requests; no-referrer drops it.

### `func (ProxyHandler) ServePreviewPassthrough`

ServePreviewPassthrough handles every request to a preview subdomain other
than /__mf/preview-auth: ordinary host-based reverse proxying, cookie
authenticated, full path passthrough — no path-based port parsing, because
the port and session already came from the Host header (port, sessionID
are parsed by splitPreviewHost in main.go's router before either preview
handler is reached). This is what replaces the old ServePreviewAsset
catch-all: with one real origin per port+session instead of a shared one,
ordinary same-origin requests — relative or absolute path, HTML document
or subresource — just resolve correctly on their own.

Silent-refresh landing page: the frontend hits
/__mf/preview-auth?t=<fresh>&next=/__mf/ok in a hidden iframe every few
minutes so the 5-minute preview cookie is renewed without reloading the
IDE. ServePreviewAuth has already re-set the cookie by the time the
browser lands here; this just answers without touching the upstream app.

## preview_ide_token_test.go

### `func TestInjectIDETokenQueryOnlyOnWebSocket`

A client-supplied tkn must never survive.

## preview_test.go

### `func TestValidPreviewPort`

ttyd must never be proxied as an app preview

## proxy.go

### `const wsTokenKeyPrefix`

The Redis key is this prefix plus the SHA-256 of the token, never the token: reading Redis must not yield a usable
terminal credential. labs.Service.MintWSToken writes the same key, so the backend and labproxy ship together; a token
minted by the other version during a rollout is refused and the client asks for a new one.

### `const wsTokenType`

wsTokenType must match labs.WSTokenType (internal/labs/service.go) — the
value MintWSToken stamps on every token it issues. Checked in addition to
Issuer so that a future config accident pointing this process's issuer
string at the same value the main API's ordinary login tokens use still
can't be mistaken for a lab WS token: nothing else in the codebase ever
sets `typ` to this value. Duplicated as a literal instead of imported
because cmd/labproxy is a separate deploy unit deliberately kept free of
the main backend's dependency graph (no Docker/K8s client, no business
logic) — see NewProxyHandler's doc comment.

### `const ttydCredentialUser`

ttydCredentialUser must match labs.TTYDCredentialUser
(internal/labs/credential.go) — duplicated as a literal for the same
reason wsTokenType is (see its doc comment above): cmd/labproxy is a
separate deploy unit deliberately kept free of the main backend's
dependency graph.

### `const containerCredentialDomain`

deriveContainerCredential must stay byte-for-byte identical to
labs.DeriveContainerCredential (internal/labs/credential.go): both
processes independently recompute the same per-session ttyd credential
from the session ID and the shared LAB_TOKEN_SECRET,
never stored in the database or handed to the browser. See that
function's doc comment for the full rationale (docs/labs.md "Proxy ↔
Container Channel Security"; docs/debug-labs.md Phase 0).
containerCredentialDomain prefixes the ttyd credential's HMAC input — must
match the copy in the other process (internal/labs/credential.go ↔
cmd/labproxy/proxy.go). Domain separation: the secret also signs auth JWTs
and the student can read their own credential inside the container, so the
HMAC input must never be able to coincide with a JWT signing input.

### `const ideCredentialDomain`

ideCredentialDomain must match labs.ideCredentialDomain
(internal/labs/credential.go) — a distinct domain from the ttyd one so the
two credentials never coincide.

### `func deriveIDECredential`

deriveIDECredential must stay byte-for-byte identical to
labs.DeriveIDECredential.

### `func deriveContainerCredential`

deriveContainerCredential must stay byte-for-byte identical to
labs.DeriveContainerCredential.

### `type ProxyHandler`

ProxyHandler upgrades browser WebSocket connections and relays them to the
per-session ttyd container. It tracks live connections via a WaitGroup so
main.go can wait for a clean drain on shutdown.

publicPathPrefix is the path the edge strips before labproxy (LABPROXY_PUBLIC_PATH_PREFIX, e.g. "/lab-ws"); used only for path-mode IDE URLs.

idePathMode enables /ide/ (ServeIDEPath), which serves student-controlled
IDE content on the app's own origin. Off unless LABPROXY_IDE_PATH_MODE is
set: a container that replaces the IDE process could otherwise run script
with the viewer's app-origin session.

trackMu orders track() against beginDrain() so wg.Add never races wg.Wait.

drainCh is closed by beginDrain; live relays send CloseGoingAway so
clients reconnect to another replica instead of waiting out the 90s drain.

### `func NewProxyHandler`

NewProxyHandler constructs a ProxyHandler with all dependencies injected.
This process never touches Docker or the Kubernetes API — resuming a
paused container is the main API's job (labs.Service.MintWSToken), done
before it ever hands out the token requests here are authenticated with.
previewDomain is LABPROXY_PREVIEW_DOMAIN — the suffix preview subdomains
(p<port>-<sessionID>.<previewDomain>) are matched against; see host.go and
preview_host.go.

Only the marker is echoed back; the token subprotocol is never selected.

### `func (ProxyHandler) rejectIfDraining`

rejectIfDraining answers 503 and reports true once shutdown has begun, so
no new preview or terminal request starts while connections are draining.

### `const pingInterval, pongWait, writeWait, ...`

Terminal WebSocket timing. The browser leg is probed with ping/pong so a
silently dead client (laptop closed, NAT dropped) frees its lease and
container connection within pongWait; writes never block longer than writeWait.

closeCodeBase + HTTP status is the application close code sent when a
terminal connect is refused after the upgrade (4401, 4429, 4503, ...),
so the client can tell a retryable failure from a terminal one.

### `func (ProxyHandler) track`

track registers a live request for drain accounting; false means shutdown has
begun and the request must be refused.

### `func (ProxyHandler) beginDrain`

beginDrain refuses new requests and tells live relays to close.

### `func closeWithStatus`

closeWithStatus sends the application close frame for an HTTP-style status.

### `func (ProxyHandler) ServeHTTP`

ServeHTTP handles the full lifecycle of a proxied lab session:
upgrade → JWT validation → session load → slot lease → ttyd dial → relay.
Refusals after the upgrade are close frames (closeWithStatus): browsers
cannot read the HTTP status of a failed WebSocket handshake.

Upgrade writes the HTTP error itself; just return.

### `func (ProxyHandler) relaySession`

relaySession pumps frames both ways until either side ends, the browser stops
answering pings, the slot lease is lost, or the process drains; then it closes
both connections and waits for the pumps so nothing outlives the request.

ttyd started with -c rejects the init frame unless AuthToken carries the
base64 credential. The browser must never hold it, so the proxy fills it in.

browser -> container

container -> browser: also feeds the terminal history ring buffer.

### `func pingLoop`

pingLoop probes the browser leg until ctx ends or a ping cannot be written.

### `func (ProxyHandler) dialTTYD`

dialTTYD opens the upstream ttyd WebSocket for sess. The "tty" subprotocol is
required (ttyd otherwise never spawns the shell), and the basic-auth
credential matches the -c user:pass entrypoint.sh gives ttyd
(docs/labs.md "Proxy ↔ Container Channel Security").

### `func (ProxyHandler) startHeartbeat`

startHeartbeat refreshes last_active_at every 5s until stop is called.

### `func relay`

relay copies WebSocket messages from src to dst until either connection
closes or encounters an error. Control frames with a null byte prefix are
filtered to avoid confusing ttyd. A non-zero readTimeout re-arms src's read
deadline per message; every write to dst is bounded by writeWait.

### `func withTTYDAuthToken`

withTTYDAuthToken sets AuthToken on ttyd's JSON init frame ({"AuthToken":…,
"columns":…,"rows":…}); any other frame, or one that is not valid JSON, passes
through unchanged.

### `const wsAuthProtocol`

wsAuthProtocol is the Sec-WebSocket-Protocol marker the browser offers
alongside the session token ("mf-lab, <token>"), keeping the token out of the
URL (access logs, Referer, history).

### `func wsTokenFromProtocols`

wsTokenFromProtocols returns the offered subprotocol that is not the marker,
requiring the marker to be present.

### `func validateWSToken`

validateWSToken parses and validates a signed HS256 JWT, returning the embedded
claims on success. Extracted as a standalone function so it can be unit-tested
without a running HTTP server.

### `const previewHeartbeatDebounce`

previewHeartbeatDebounce bounds how often preview traffic (HTTP passthrough
and WebSocket upgrades — see previewTarget in preview.go, the single
choke point every preview request resolves through) is allowed to write
last_active_at. Matches the terminal relay's own 5s ticker interval
(ServeHTTP above) so both paths keep a session's idle clock alive at the
same granularity, without a DB write on literally every preview request —
a student's app can easily fire many requests per second.

### `func (ProxyHandler) writeHeartbeat`

writeHeartbeat records activity for sessionID in Redis (labheartbeat),
which the server's lab jobs flush to last_active_at once a minute. Called on
the terminal relay's own ticker (already interval-bound, so no further
debounce needed there) and, via heartbeatPreview below, once per debounce
window for preview traffic. A failed write is logged and swallowed — a
heartbeat miss costs nothing worse than a session idle-pausing a little
earlier than ideal, never a failed request.

### `func (ProxyHandler) heartbeatPreview`

heartbeatPreview is writeHeartbeat's debounced counterpart for preview
traffic (docs/debug-labs.md "Pre-existing problems": only the terminal
relay updated last_active_at, so a student working only in the preview
pane got idle-paused). Redis SetNX provides the debounce — the same
primitive VerifyTask's rate limit already uses (service.go) — so at most
one process across every replica writes the DB per session per window,
no matter how many preview requests land inside it. Best-effort: a Redis
error fails open (heartbeat skipped this round, not the request), since
this must never block or fail the preview response it rides along with.

### `func (ProxyHandler) tokenIsLive`

tokenIsLive checks the Redis registry MintWSToken writes every token into
(labs.Service.MintWSToken's doc comment) — a second factor alongside the
JWT signature/expiry that lets a specific token be revoked (DEL) without
needing to end the session it belongs to. Fails CLOSED on a Redis error
(audit M-20): without the registry a revoked token could not be told from
a live one, so a Redis outage rejects new terminal connects (existing
relays are unaffected) rather than accepting possibly-revoked tokens.
Used by preview, whose token is reused across requests.

### `func (ProxyHandler) consumeToken`

consumeToken atomically takes the token out of the registry (GETDEL), so a
terminal token authorises exactly one connect and a leaked one is useless
after the owner's own connect. Same fail-closed behaviour as tokenIsLive.

### `const wsTokenKeyPrefix`

wsTokenKeyPrefix must match labs.WSTokenKeyPrefix (internal/labs/service.go).

### `func (ProxyHandler) authorizeSession`

authorizeSession validates the WebSocket token (consuming it) and loads its
session; a non-zero status is the rejection to answer with.

IDOR guard: token's user_id must match the session's owner.

labproxy has no Docker/Kubernetes API access — resuming a paused
container is the main API's job, done synchronously inside
labs.Service.MintWSToken before it ever hands out the token this
request is authenticated with (see that method's own doc comment).
The client always mints a fresh token before connecting, so reaching
here with status still "paused" means the token is stale (session got
idle-paused again after minting) rather than something this process
can fix — reject and let the client re-mint, which resumes it.

## proxy_heartbeat_test.go

### `func flushHeartbeats`

flushHeartbeats lands pending Redis heartbeats in Postgres, as the server's
lab jobs do each minute.

### `func TestHeartbeatPreview_Debounced`

TestHeartbeatPreview_Debounced is the behavior item 3 of Phase 0 exists
for: repeated preview traffic for the same session must write
last_active_at at most once per previewHeartbeatDebounce window, matching
the terminal relay's own 5s cadence (ServeHTTP) — never once per request.

Postgres timestamptz keeps microseconds; truncate so Equal compares the
value that round-trips through the DB.

Force the DB row backwards so a second write (if not debounced) would
be observable, then call again immediately — within the debounce
window the Redis key from the first call must still be set, so this
call must be a no-op.

## proxy_test.go

### `func TestDeriveContainerCredential`

TestDeriveContainerCredential covers the ttyd auth fix (docs/labs.md
"Proxy ↔ Container Channel Security"; docs/debug-labs.md Phase 0):
deterministic per (secret, sessionID), and different for any different
input — the property the whole scheme depends on, since labs.
writeTTYDCredential and this function must independently land on the
exact same value for the same session, and a different student's session
must never collide.

### `func TestDeriveContainerCredential_KnownVector`

TestDeriveContainerCredential_KnownVector pins the exact algorithm
(HMAC-SHA256, hex-encoded) against an independently computed value
(Python hmac/hashlib). labs.DeriveContainerCredential
(internal/labs/credential.go) has the identical test with the identical
expected string — the two implementations are duplicated on purpose (see
deriveContainerCredential's doc comment) and must never silently drift
apart, or the container's credential and the one labproxy presents on
connect stop matching.

## redact.go

### `var secretRules`

secretRules scrub credentials from terminal text before it is stored
(termRecorder). Replacements keep the key name so history stays readable.
Known limit: secrets that are encoded (echo X | base64 -d) or typed into an
interactive program are not detectable.

### `func redact`

redact replaces secrets in s with [REDACTED]. Idempotent.

## relay_test.go

### `func wsPair`

wsPair returns a connected (client, server) websocket pair over httptest.

### `func TestRelay_SilentSourceTimesOut`

A browser that stops answering must end the relay once its read deadline
passes, instead of holding the lease and container connection forever.

### `func TestRelay_FiltersControlFramesAndRecords`

ttyd NUL-prefixed control frames are dropped; everything else is recorded
and forwarded.

### `func TestCloseWithStatus_UsesApplicationCloseCode`

Refusals after the upgrade carry 4000+status so the client can tell a
final failure (429) from a retryable one (502).

### `func TestProxyHandler_BeginDrain`

Shutdown must refuse new connects and signal live relays exactly once.

idempotent: a second close(drainCh) would panic

### `func TestTermRecorder_CloseFlushesTail`

The tail written just before the session ends must reach Redis (close
flushes), not wait for the next chunk boundary.

## termhistory.go

### `const termHistoryKeyPrefix, termHistoryMaxChunks, termChunkBytes, ...`

Terminal history ring buffer (docs/labs.md "Terminal history source"): the
terminal relay records recent PTY output per session so the AI hint and
diagnosis prompts can see what the student actually ran and got back.
Stored as a bounded Redis list of chunks (newest first), keyed by session
id, expiring on its own. Must match labs.TerminalHistoryKeyPrefix.

termHistoryMaxChunks × termChunkBytes bounds one session's history
(~200 KB worst case; hint prompts only ever read the last ~4 KB).

ttydOutputPrefix is the first byte of a ttyd server->client OUTPUT frame.

### `type termRecorder`

termRecorder buffers a session's terminal output and flushes it to Redis in
bounded chunks from its own goroutine, so a slow Redis never stalls the
relay. record is non-blocking (a full queue drops the frame: history is a
hint aid, not a log); close flushes the tail and must be called after the
last record.

### `const termFrameQueue`

termFrameQueue bounds frames waiting for the flusher goroutine.

### `func (termRecorder) record`

record takes one raw ttyd frame; only output frames are kept.

### `func (termRecorder) close`

close stops the recorder after flushing everything already recorded.

### `func (termRecorder) run`

run accumulates frames and flushes on size or on the timer, so a quiet
terminal's last output still lands within termFlushInterval.

### `func (termRecorder) flush`

flush pushes the buffered output (split into <= termChunkBytes chunks),
trims the list, and refreshes its TTL. Best-effort: history is a hint aid,
never worth failing or slowing the terminal.

Redact before storing; a secret split across two flushes is not caught.

## attach.go

### `func attachmentCanWrite`

Read from Postgres for every input frame. A cached grant would keep working after a revoke, and people type slowly enough for one indexed read a frame. An error counts as no grant.

### `func serveViewer`

A viewer never holds a connection to the container. It receives what the learner's relay publishes and sends input back through it, so it only sees terminals the learner has open. Raw ttyd frames from a viewer are ignored: only the JSON input message is read. The recheck every 2 seconds is the backstop for a lost Redis message.

## share.go

### `type termShare`

One for each learner connection. ttyd starts a shell for each connection, so output carries a random terminal id. It publishes only while a viewer's 30-second watch lease is live.

### `func (termShare) browserFrame`

Reads only the terminal size from learner frames. Input frames are not looked at, so key presses cannot reach a recording.

### `func (termShare) output`

Recorded output is grouped into 100 ms pieces and an unfinished UTF-8 character waits for its rest. Masking works on one piece at a time, so a secret split between two pieces can pass: it is best effort, and docs/labs.md says so.
