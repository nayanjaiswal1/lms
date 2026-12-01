# Multi-account (Google-style account switcher)

Status: shipped behind the org feature `multi_account` (backend `RequireFeature` on the switch route, frontend `AccessGate`). Owner: auth. One active account per browser; any number (cap 5) of other accounts linked to the device and switchable without a password.

## Approach

A browser keeps a **list of signed-in accounts on the server**. Each account is an ordinary `refresh_tokens` family. New: a link between the browser and each family, and a switch operation.

- **Cookie:** `device_id` (httpOnly, 256 random bits, ~400 days). Holds no credential; only its SHA-256 hash is stored. `access_token` / `refresh_token` / `csrf_token` still describe only the active account, so `proxy.ts`, `authHeaders()` and every API call are unchanged.
- **Table:** `device_accounts(device_hash, user_id, family_id, created_at, last_used_at)`, PK `(device_hash, user_id)`, `user_id` FK `ON DELETE CASCADE`.
- **Link on sign-in:** `mintSession` (password, passkey, social, MFA all end there) upserts the link. "Add account" is therefore just "open the login form while signed in"; no flag survives MFA or OAuth hops.
- **Adopt the outgoing session:** when a sign-in request carries a valid `refresh_token`, that family is linked too, so sessions that predate this feature join the list the first time a second account is added. Refresh also upserts (`last_used_at`, cookie bootstrap).
- **Switch** `POST /api/auth/accounts/switch {user_id}`: verifies the device link, a live family and that the account is not locked; mints a new token **inside the target's existing family**, revoking the orphaned previous token (one statement, so it cannot revive a family being revoked); sets all three cookies. The previous account's family is left untouched (see pitfall 1).
- **Endpoints** (authenticated + CSRF group, next to `/api/auth/sessions`):
  - `GET /api/auth/accounts` — linked live accounts (fresh name/email/avatar), `current`, `can_add`.
  - `POST /api/auth/accounts/switch`
  - `DELETE /api/auth/accounts/{user_id}` — revoke that family + unlink (removing the active one behaves like logout).
  - `POST /api/auth/accounts/signout-all` — revoke every family on the device, clear device + cookies.
- **Cap 5:** the UI hides "Add account" at the cap (`can_add`). `mintSession` is the backstop: at the cap it unlinks the least-recently-used link (the session itself stays valid, it just leaves the chooser). Login is never blocked.
- **Stale tabs:** `apiFetch` sends `X-Account-Id` (from a `<meta name="account-id">` rendered by `AccountSyncGuard`); the backend answers 409 on mismatch and the tab shows a blocking "Reload" dialog. A switch also notifies other tabs over a BroadcastChannel.
- **Signed-out chooser (not built):** `GET /api/auth/accounts/device` lists the remaining accounts, but `/login` does not yet offer "continue as ...". ponytail: switching needs an authenticated session, so a signed-out switch needs a public backend endpoint; after signing out the user signs in normally.
- **Diary drafts** are keyed by entry id so a switch never shows another account's draft.

## Pitfalls and decisions

Backend
1. Reuse detection: switching away must not rotate or revoke the old account's token. Switching back mints in that family and revokes the orphan.
2. A `proxy.ts` refresh in flight with the old cookie can undo a switch. Mitigation: hard navigation + BroadcastChannel reload; cookies are always set as a triple so no mixed state.
3. The session limit (`createSessionFamily`) can revoke a linked family from another device; list returns only live families, dead links are removed lazily.
4. logout-all / password change / lock revoke tokens and bump `session_version`; the chooser drops those accounts silently.
5. Switch skips MFA (same trust as refresh). Access token tagged `account_switch`.
6. Cleanup: expired links removed by the existing refresh-token cleanup job.
7. Audit events `account_linked`, `account_switched`, `account_unlinked` + labels in the Audit tab.
8. Pre-feature sessions: lazily linked (adopt at sign-in, upsert at refresh).
9. OAuth: add-account must send `prompt=select_account` (Google) or GitHub would silently re-pick the same user.
10. Frontend auth fetch helper forwards no browser cookies today; sign-in calls must forward `device_id` + `refresh_token`.

Frontend
1. Stale tabs: BroadcastChannel reload + hard navigation after switch.
2. Per-browser state keyed by user: diary draft key gets the user id; `last_page` cookies cleared on switch.
3. `/login` must show the form when `?add=1` even while signed in.
4. Sign out = revoke active account only, then chooser if others remain; "Sign out of all" for shared computers.
5. Switch destination reuses `resolveLoginDestination` rules (onboarding / org select).
6. Legal: document `device_id` on `/legal/cookies`.

Accepted trade-offs: anyone at an unlocked browser can switch to a linked account without a password (same as Google; "Sign out of all" is the escape hatch). One active account per browser, not per tab.

## Phases

1. Backend: migration 016, `device_accounts` helpers, shared session-minting helper reused by switch, link in `mintSession`/refresh, four endpoints + public device list, OAuth `prompt`, auth events, cleanup.
2. Backend tests (logic that can break only): foreign-device switch rejected, revoked/locked rejected, old family survives a switch, cap LRU, one link per user, logout-all drops links.
3. Frontend: cookie forwarding in the auth fetch helper, server actions, shared account list in both user menus, login chooser + add-account entry, BroadcastChannel, draft key, `last_page` reset, legal page.
4. Verify on the ideapad stack with two real accounts; `go vet`, `tsc`, lint.
