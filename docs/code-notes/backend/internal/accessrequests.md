# backend/internal/accessrequests

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func (Router) RegisterPublicRoutes`

RegisterPublicRoutes mounts the anonymous request form endpoint. Mounted
outside the authenticated group; the /api/public/ prefix gives it the
per-IP public rate limit, captcha guards it like /register, and the small
auth body cap applies because the caller is anonymous.

### `func (Router) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the platform admin's (super_admin) review
queue. Caller must already be inside an authenticated group.

Approving invites into the default org, which only the owner administers.

### `func (Router) submit`

submit always answers the same way, whether or not the email already has an
account or a request, so the form cannot be used to probe for accounts.

### `func (Router) getSignupMode`

getSignupMode is served both anonymously (/register picks its form from it)
and to the platform switch.

### `func review`

review resolves the reviewer and the request id shared by approve and decline.

## repo.go

### `package`

Package accessrequests lets a visitor ask for an account while sign-ups are
closed (SIGNUP_MODE=closed). A platform admin approves a request, which
queues an ordinary org invite through the invite.bulk job, or declines it.

### `const adminNoticeSubject, PlatformQueuePath`

PlatformQueuePath mirrors ROUTES.PLATFORM_ACCESS_REQUESTS in frontend/lib/routes.ts.

### `func (Repo) NotifyEnabled`

NotifyEnabled reports whether the admin gets the new-request email (default on).

### `func (Repo) SetNotify`

SetNotify saves the admin's new-request email preference.

### `type Request`

Request is one row of access_requests.

### `func (Repo) Submit`

Submit records a request and, in the same statement, queues one email.send
notification per active super_admin so the queue gets looked at. Asking
again while one is pending refreshes it rather than adding a second row
(uq_access_requests_pending_email); the per-request, per-admin idempotency
key means a refresh does not email the admins again.

### `func (Repo) ListPending`

ListPending returns one page of open requests, newest first.

### `func (Repo) Approve`

Approve marks a pending request approved and, in the same transaction,
queues the invite.bulk job that creates the org invite and emails it. The
job is keyed on the request, so approving twice cannot invite twice.

The invite job checks the inviter's org role (CanGrantRole); fail here
with a clear error instead of in a background retry loop.

### `func (Repo) Decline`

Decline closes a pending request without inviting.

## repo_db_test.go

### `func TestSubmitNotifiesActiveSuperAdminsOnce`

TestSubmitNotifiesActiveSuperAdminsOnce: only active super_admins who have not
opted out get the notice, and a refresh of the same pending request does not re-notify them.

### `func TestSignupModeSavedValueWinsOverEnv`

TestSignupModeSavedValueWinsOverEnv: SIGNUP_MODE is only the starting value;
a mode saved from the UI replaces it, and the CHECK rejects anything else.

Only the accepted change is audited, with the mode it replaced.

### `func TestReviewIsAudited`

Approving and declining a request are audited with the reviewer as actor; the
approve also needs the reviewer to be able to invite into the default org.

already decided: no second row
