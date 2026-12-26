# backend/internal/onboarding

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## appearance_db_test.go

### `func TestAppearanceSaveRoundTrip`

What the appearance dialog saves must come back from GET, partial saves must
leave the other fields alone, and invalid values must be rejected untouched.

## handler.go

### `func NewHandler`

NewHandler constructs an onboarding Handler.

### `type saveRequest`

─── request / response types ─────────────────────────────────────────────────

saveRequest covers both onboarding-wizard fields and personalization prefs.
All fields are optional; only non-nil fields are written.

Onboarding wizard (v1)

Onboarding wizard (v2)

Personalization

UIPrefs holds appearance settings by registered key (see uiPrefSpecs); unknown keys are rejected.

### `type profileResponse`

profileResponse is the full user profile returned by GET /api/user/onboarding.

Onboarding wizard (v1)

Onboarding wizard (v2)

Personalization

### `func (Handler) HandleSave`

─── HandleSave ───────────────────────────────────────────────────────────────

HandleSave upserts the profile for the authenticated user.
Any non-nil field overwrites the stored value; omitted fields are preserved.
Send completed=true to finalize the onboarding wizard.

### `func (Handler) HandleGet`

─── HandleGet ────────────────────────────────────────────────────────────────

HandleGet returns the full personalization + onboarding profile.
Returns a zero-value profile (all nulls) if none has been saved yet.

No profile row yet — return the zero-value profile (all nulls)

### `var accentHex`

─── Appearance preferences (user_profiles.ui_prefs) ──────────────────────────

### `type prefSpec`

prefSpec checks one registered preference value (JSON-decoded: strings, float64 numbers, bools).

### `var uiPrefSpecs`

uiPrefSpecs is the registry of UI preference keys the API accepts. A key not
listed here is rejected, so nothing arbitrary can be written into ui_prefs.
To add a setting, register it here (and read it in the frontend).

Not appearance, but the same per-account switch: "off" stops the too-many-at-once reminder.

Which view /diary opens on when the URL names none.

The coding practice workspace: layout, code editor, shortcuts and timer.

`locale` is the interface language (docs/i18n.md). It lives here and not in `user_profiles.language`, whose default hides
whether the user ever chose.

`leaderboard_name` "on" shows the learner's name on the global leaderboard. Missing means off.

### `func validateUIPrefs`

validateUIPrefs returns "ui_prefs.<key>" → message for every unregistered key
or invalid value; empty when all given entries are valid.

### `func uiPrefsPatch`

uiPrefsPatch is the JSON merged into ui_prefs; validateUIPrefs has already run.
