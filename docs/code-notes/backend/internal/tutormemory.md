# tutormemory

Feature doc: [tutor-memory.md](../../../tutor-memory.md).

## memory.go

### `func (Service) Merge`

The save is an optimistic write: an existing row is updated only when `updated_at` still equals the value read
before the AI call, and a missing row is inserted with `ON CONFLICT DO NOTHING`. A clear or switch-off during the
call therefore wins, and the summary of turns the learner just deleted is dropped. A parse failure is permanent
(retrying the same prompt would not help); a quota rejection returns nil so the job does not retry against the
limit. `TestMergeScopeClearAndDisable` (DB) covers org scope, the no-new-turns skip, clear and switch-off.

### `func Bound`

Caps after the model answers, never trusting the prompt's length request: summary in runes (the DB CHECK counts
characters), topics trimmed, de-duplicated case-insensitively and cut to 10.

### `func (Service) ScheduleMerge`

`RunAt` is the end of the current 30-minute window and the idempotency key names that window, so every chat
message in the window maps to the same job row.
