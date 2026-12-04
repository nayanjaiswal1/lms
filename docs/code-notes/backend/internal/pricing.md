# backend/internal/pricing

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func (Handler) ListPublic`

ListPublic serves one landing page's pricing section — audience is
required so a caller can never accidentally render the wrong page's tiers.

### `func (Handler) AdminList`

AdminList returns every tier across both audiences for the /platform/pricing
admin page.

### `func (Handler) AdminUpdate`

AdminUpdate edits an existing tier's display fields. id, audience, and
position are not accepted here — see Service.Update's own comment on why
the tier catalog's shape is fixed and only its content is editable.

## models.go

### `type Tier`

Tier is one row of a marketing pricing table — the individual (Free/Plus/
Pro) or org (Starter/Growth/Enterprise) landing page section. Presentational
only: there is no billing backend behind CTADisabled, same as the static
PLAN_TIERS placeholders this replaced (see frontend/lib/features.ts).

## repo.go

### `func (Repo) ListByAudience`

ListByAudience returns the published tiers for one landing page, ordered
for direct display — the audience the public /api/public/pricing endpoint
always passes explicitly (there is no "both" case for a single page).

### `func (Repo) ListAll`

ListAll returns every tier across both audiences, for the platform admin
page that edits the whole pricing table at once.

### `func (Repo) Update`

Update overwrites the editable fields of an existing tier (id, audience,
and position are structural — fixed by the seed migration, not editable
through this admin surface) and stamps who changed it.

## routes.go

### `type Router`

Router wires the pricing domain into the main chi router.

### `func (Router) RegisterPublicRoutes`

RegisterPublicRoutes mounts the anonymous read used by the / and /org
landing pages — no auth, same as the public course catalog.

### `func (Router) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the platform admin's (super_admin) pricing
editor. Caller must already be inside an authenticated group (RequireAuth
+ RequireCSRF), matching every other RegisterPlatformRoutes in this repo.

## service.go

### `func (Service) ListByAudience`

ListByAudience validates the audience query param before hitting the DB —
the two landing pages always pass one explicitly, so an empty/unknown
value is a caller bug, not a legitimate "give me nothing" request.

### `func (Service) Update`

Update trims and validates the editable fields of a tier before writing.
CTAHref is required exactly when the CTA is enabled — a live button with
nowhere to go, or a disabled "Coming soon" button that silently links
somewhere, are both admin mistakes worth rejecting at the API boundary
rather than shipping to the public landing page.
