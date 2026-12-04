# backend/internal/platformsettings

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## platformsettings.go

### `package`

Package platformsettings holds platform-wide switches a super_admin changes
from the UI: the sign-up mode (SIGNUP_MODE only supplies the value until
someone saves one), the site banner and read-only maintenance mode (see
sitestatus.go).

### `func SignupMode`

SignupMode returns the saved sign-up mode, or fallback (SIGNUP_MODE) when
none was saved yet. Read per request: it is one primary-key lookup, and every
replica sees a switch at once.

### `func SignupClosed`

SignupClosed reports whether new accounts need an allowlisted email or an invite.

### `func SetSignupMode`

SetSignupMode saves mode (open or closed; the table CHECK enforces it).

## sitestatus.go

### `const keySiteBanner, keyMaintenance, MaxMessageLen, ...`

MaxMessageLen bounds banner and maintenance text (runes).

### `var ErrInvalid`

ErrInvalid marks input the caller can fix; the message is safe to show.

### `type Banner`

Banner is the site-wide notice shown in the app shell and on public pages.
It is stored as JSON under one platform_settings row; the row's updated_at
is the banner's version, so editing it brings back a dismissed banner.

### `func (Banner) ActiveAt`

ActiveAt reports whether the banner is inside its optional window: shown from
StartsAt (inclusive) until EndsAt (exclusive); a missing bound is open-ended.

### `func (Banner) Validate`

Validate normalizes the banner (trims the message) and rejects bad input.

### `type Maintenance`

Maintenance is the read-only switch: while Enabled, the API refuses writes
from everyone but platform staff.

### `const DefaultMaintenanceMessage`

DefaultMaintenanceMessage is shown when staff turn the switch on without text.

### `type SiteStatus`

SiteStatus is what every visitor may see: the banner when it is inside its
window, and the maintenance switch.

banner row's updated_at; zero without a banner

### `func ReadSiteStatus`

ReadSiteStatus returns the stored banner (even outside its window; callers
filter with ActiveAt) and maintenance state in one lookup.

### `func MaintenanceOn`

MaintenanceOn is the per-write check: one primary-key lookup.

### `func SetBanner`

SetBanner saves the banner (validated) and audits the change. It returns the
banner as stored, so the editor shows the normalized text.

### `func ClearBanner`

ClearBanner removes the banner and audits it.

### `func SetMaintenance`

SetMaintenance turns read-only mode on or off and audits it. An empty
message falls back to DefaultMaintenanceMessage. It returns the state as
stored, default message included.

### `func saveJSON`

saveJSON upserts key (or deletes it when val is nil) and records the audit
entry in the same transaction.
