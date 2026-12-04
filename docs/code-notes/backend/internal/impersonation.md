# backend/internal/impersonation

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## impersonation.go

### `package`

Package impersonation is the read-only "view as user" session store: a
platform owner opens a time-limited, reasoned session on one ordinary
account, and the auth middleware then serves that account's data while
refusing every write (middleware.RequireAuth).

Start and end write platform_audit_logs rows in the transaction of the
change. The viewed user lists past sessions from their security settings.

### `const CookieName, TTL, ReasonMax, ...`

CookieName holds the session id next to the staff member's own session.

TTL is how long one session lasts.

ReasonMax bounds the reason (also a CHECK on the table).

EndPath is the one write allowed while viewing: it ends the session.

### `type Session`

Session is one open (or past) view-as session.

### `type Store`

Store reads and writes impersonation_sessions.

erasedReason is users.status_reason of an erased account.

### `func NewStore`

NewStore builds the store. erasedReason is privacy.DeletionReason.

### `func (Store) Start`

Start opens a session for actorID on targetID. An actor's earlier session,
when it is still open, is closed first (an expired one is audited as expired).

### `func closeOpen`

closeOpen ends every still-open session of actorID, auditing each as ended
by the actor or, when its time ran out, as expired.

### `func (Store) End`

End closes the actor's session sessionID.

### `type Active`

Active is the live session the cookie names, when actorID owns it, it has
neither ended nor expired, the actor is still a platform owner and the
target is still an ordinary account.

### `func (Store) Lookup`

Lookup resolves the cookie's session for actorID. A nil result with a nil
error means the cookie is stale and must be ignored. defaultOrgID mirrors the
org a normal sign-in of the target would land in.

### `type Entry`

Entry is one past session as the viewed user sees it.

### `func (Store) ListForUser`

ListForUser returns the most recent sessions on userID's account, newest
first. ended_at is the end, or the expiry when nobody ended it.

### `func SafeMethod`

SafeMethod reports whether a request method cannot change anything.

## impersonation_db_test.go

### `func TestViewAsSessions`

Refused targets write nothing.

Another staff member's cookie value is useless.

The viewed user sees it, with the reason.

Ending twice: the second finds nothing.

A session whose time ran out stops resolving and is audited as expired.

Starting a new view closes the one still open.
