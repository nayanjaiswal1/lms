# backend/internal/authevents

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## authevents.go

### `package`

Package authevents is the single emitter for the append-only auth_events
security trail (DPDP / CERT-In audit requirement). Every sensitive
account action funnels through Emit so IP truncation, UA hashing and
failure handling live in one place.

### `const Login, LoginFailed, PasswordReset, ...`

Event names stored in auth_events.event.

### `func TruncateIP`

TruncateIP keeps only the first three octets of an IPv4 address, or the /48
prefix of an IPv6 address, so a stored value cannot pinpoint one device.

### `func UAHash`

UAHash returns a short stable digest of the User-Agent so sessions can be
correlated without storing the raw header.

### `func Emit`

Emit appends one event. userID may be empty (failed login for an unknown
account). A write failure is logged at error level and never silently
dropped; it does not fail the caller's request because the action it
describes has already happened. The write uses a detached context so a
client disconnect cannot lose the record.

## authevents_test.go

### `func TestEmitIsAppendOnly`

Emit stores a truncated IP and a UA hash; the table then refuses UPDATE and
DELETE.
