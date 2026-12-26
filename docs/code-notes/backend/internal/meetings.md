# backend/internal/meetings

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

Feature: [docs/session-booking.md](../../../session-booking.md#meeting-links-google-meet-zoom).

## google.go

### `func (googleMeet) Ensure`

Google accepts a caller-chosen event id made of 0-9 and a-v, so the session's
UUID without dashes is valid. A deleted event keeps its id and comes back as
`cancelled`; the patch confirms it again instead of failing on 409.
`guestsCanSeeOtherGuests` is off so members of a group session do not see each
other's addresses.

### `func googlePatch`

A pending conference is never requested again: reading the event later is
enough. Only a conference that Google reports as `failure`, or one that is
missing, gets a new request.

## zoom.go

### `func (zoom) find`

Zoom offers no idempotency key. The agenda starts with `Session ref: <id>`, so a
create whose answer was lost is found again in the list of upcoming meetings.
ponytail: reads at most 10 pages of 300; an account with more upcoming meetings
gets an error (never a second room). Store a per-session host or use the
`tracking_fields` filter if that is ever reached.

### `zoomSettings` in `Ensure`

The organization's account is the host and is normally not in the call, so
`join_before_host` is on and the waiting room is off. Otherwise nobody could
start the session.

## service.go

### `func (*Service) CompleteConnect`

The state row is deleted before the code is exchanged, so it works once even if
the exchange fails. It is matched on the signed-in user, which stops someone
from attaching their own account to another admin's organization.
Google lets a person untick a scope; without the calendar scope or a refresh
token the connection would fail later, so it is refused here.

### `func (*Service) accessToken`

The row lock is held during the refresh call (15 s timeout). Zoom refresh tokens
work once, so two replicas refreshing together would lose the connection.
`invalid_grant` and `invalid_token` commit the `expired` status; every other
failure is temporary. The provider's error text is not passed on, because it can
echo request data.

### `func (*Service) RequestLinkTx`

Runs in the booking transaction and never calls a provider. A nil service or no
configured provider means manual links.

## sync.go

### `func (*Syncer) claim` and `func (*Syncer) finish`

A claim moves `link_next_at` five minutes ahead; that value is the lease. A
cancel or reschedule during the call overwrites it, so `finish` sees a different
value, keeps the newer request and makes it due now. A worker that dies leaves a
row that becomes due again. A repeated run is harmless because every provider
call first reads the remote state.
