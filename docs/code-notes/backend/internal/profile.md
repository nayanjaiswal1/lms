# backend/internal/profile

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `type Handler`

Handler exposes the profile domain over HTTP.

### `func newHandler`

newHandler constructs a Handler from a Service.

### `const permViewMemberProfile`

permViewMemberProfile lets a caller read the full profile of any active
member of their org — the member-management permission, since this is the
private profile an org admin reviews when managing members.

### `func (Handler) HandleGetMyProfile`

─── shared helpers ──────────────────────────────────────────────────────────

─── HandleGetMyProfile ───────────────────────────────────────────────────────

HandleGetMyProfile handles GET /api/profile/me.

### `func (Handler) HandleGetMyOverview`

─── HandleGetMyOverview ──────────────────────────────────────────────────────

HandleGetMyOverview handles GET /api/profile/me/overview.

### `func (Handler) HandleUpdateProfile`

─── HandleUpdateProfile ──────────────────────────────────────────────────────

HandleUpdateProfile handles PATCH /api/profile/me.

### `func (Handler) HandleUploadAvatar`

─── HandleUploadAvatar ───────────────────────────────────────────────────────

HandleUploadAvatar handles POST /api/profile/me/avatar.

### `func (Handler) HandleDeleteAvatar`

─── HandleDeleteAvatar ───────────────────────────────────────────────────────

HandleDeleteAvatar handles DELETE /api/profile/me/avatar.

### `func (Handler) HandleGetMySkills`

─── HandleGetMySkills ────────────────────────────────────────────────────────

HandleGetMySkills handles GET /api/profile/me/skills.

### `func (Handler) HandleAddSkill`

─── HandleAddSkill ───────────────────────────────────────────────────────────

HandleAddSkill handles POST /api/profile/me/skills.

### `func (Handler) HandleRemoveSkill`

─── HandleRemoveSkill ────────────────────────────────────────────────────────

HandleRemoveSkill handles DELETE /api/profile/me/skills/{skillID}.

### `func (Handler) HandleGetUserProfile`

─── HandleGetUserProfile ─────────────────────────────────────────────────────

HandleGetUserProfile handles GET /api/profile/user/{userID}.
Requires authentication. Holders of admin.manage_members can view the profile
of an active member of their org; everyone else can only view their own.

Resolved live from effective_permissions (Redis-cached, invalidated on
every role change), never from the JWT: a just-demoted admin loses
access immediately.

### `func (Handler) HandleGetPublicProfile`

─── HandleGetPublicProfile ───────────────────────────────────────────────────

HandleGetPublicProfile handles GET /api/profile/public/{slug}.
No authentication required.

### `func containsStr`

─── helpers ─────────────────────────────────────────────────────────────────

## models.go

### `const ExperienceBeginner, ExperienceIntermediate, ExperienceAdvanced, ...`

─── Enumeration constants (mirror DB CHECK constraints) ─────────────────────

### `var ValidDefaultLandingPages`

ValidDefaultLandingPages mirrors the user_profiles_default_landing_page_check
DB constraint and frontend/lib/constants.ts's DEFAULT_LANDING_PAGE_OPTIONS —
keep all three in sync. Restricted to routes with no feature/permission gate
(see frontend/lib/nav.ts's ALL_NAV_ITEMS) so the chosen page is always
reachable regardless of the user's org features or RBAC permissions.

### `var QuestionDifficultyLevels`

QuestionDifficultyLevels is the canonical ordering of question.difficulty
values (mirrors the questions table CHECK constraint). Used to zero-fill
the profile overview's difficulty breakdown so every level always appears.

### `var ErrNotFound, ErrConflict, ErrForbidden, ...`

─── Domain errors ─────────────────────────────────────────────────────────────

### `type Profile`

─── Domain types ──────────────────────────────────────────────────────────────

Profile is the full, private representation of a user's profile.
Returned to the profile owner and privileged viewers (admin, super_admin).

### `type SocialLinks`

SocialLinks holds a user's optional public contact links.

### `type Stats`

Stats aggregates a user's platform activity counters.

### `type DifficultyCount`

DifficultyCount is the solved/total count for one question difficulty level.

### `type CalendarDay`

CalendarDay is one active day in a user's submission activity calendar.

### `type RecentActivityItem`

RecentActivityItem is one recent assessment attempt for a user.

### `type LanguageCount`

LanguageCount is the count of distinct questions a user has solved with an
accepted coding submission in a given language.

### `type ProfileOverview`

ProfileOverview is the aggregate payload powering the LeetCode-style
profile overview: difficulty breakdown, submission activity calendar,
recent activity, and language breakdown. All fields are derived from real
attempt/question/submission data — there is no followers/discuss/
reputation data source, so those sections are intentionally absent from
this payload.

### `type PublicProfile`

PublicProfile is the limited view of a profile visible to anonymous visitors
when public_enabled is true. Privacy flags gate optional sections.

### `type PublicCertificate`

PublicCertificate is the portfolio-facing view of an earned certificate —
no user_id/attempt_id, just enough to display and link to the same
cert_uuid that GET /api/certificates/:uuid independently verifies. Always
shown when present (unlike Skills/Stats) since each certificate is already
individually public via its own verification link.

### `type UpdateProfileInput`

─── Input types ───────────────────────────────────────────────────────────────

UpdateProfileInput carries the caller-supplied fields for a profile update.
Only non-nil pointer fields are applied; omitted fields are left unchanged.

LastPage is the browser route the user was last on ("resume where I
left off"); the frontend proxy syncs it in the background.

### `type AddSkillInput`

AddSkillInput is the payload for adding a new skill to a user's profile.

## preferences_db_test.go

### `func TestPreferencesPatchRoundTrip`

The Preferences page saves partial batches with PATCH /api/profile/me: what it
sends must come back from GET, and a later partial batch must not touch the rest.

## repo.go

### `type Repo`

Repo is the data-access layer for the profile domain.
All methods are scoped to the calling user — no org filtering needed here.

### `func NewRepo`

NewRepo constructs a Repo over the shared connection pool.

### `func (Repo) tx`

tx runs fn inside a transaction, rolling back on error and committing on success.

### `func (Repo) GetLockedFields`

GetLockedFields returns the union of locked_fields set by bulk-import
admins across every group_member_details row for userID. A student who
belongs to multiple groups gets the most restrictive combination.

### `func (Repo) GetProfile`

─── GetProfile ───────────────────────────────────────────────────────────────

GetProfile returns the full profile for userID by LEFT JOINing users and
user_profiles. When no user_profiles row exists the profile columns are nil /
zero-value. Skills, social links, and stats are NOT populated here; the
service loads them in separate calls and sets them on the returned struct.

### `type skillJSON`

─── GetSkills ────────────────────────────────────────────────────────────────

skillJSON mirrors one element of user_profiles.skills (jsonb array).

### `func (Repo) GetSkills`

GetSkills returns all skills for userID (from user_profiles.skills),
ordered by skill name ASC. Returns an empty slice when the user has no
profile row or an empty skills array.

### `func (Repo) GetSocialLinks`

─── GetSocialLinks ───────────────────────────────────────────────────────────

GetSocialLinks returns social links for userID from user_profiles. Returns
nil (not ErrNotFound) when no profile row exists, or when it exists but no
link has ever been set, so the caller can treat it as "links not yet set".

### `func (Repo) GetStats`

─── GetStats ─────────────────────────────────────────────────────────────────

GetStats returns aggregated stats for userID. Enrollment/completion/streak
counters come from user_stats (zero when no row exists); every other count is
derived from its source table so it can never drift.

Completed roadmaps are the user's roadmap paths whose status was derived as completed.

### `func decodeLearning`

─── UpsertProfile ────────────────────────────────────────────────────────────

decodeLearning reads the stored learning prefs; an empty object yields the defaults.

### `func (Repo) UpsertProfile`

UpsertProfile upserts user_profiles for userID and optionally updates
users.name. The tx parameter is non-nil when the call is part of a larger
transaction (e.g. when social links are also being written). Only non-nil
pointer fields are applied; existing values are preserved via COALESCE.
Returns ErrConflict when display_name or profile_slug is taken.

### `func (Repo) UpsertProfileSlug`

UpsertProfileSlug sets profile_slug for userID.
Returns ErrConflict when the slug is taken by another user.

### `func (Repo) UpdateAvatar`

─── UpdateAvatar / DeleteAvatar ─────────────────────────────────────────────

UpdateAvatar sets users.avatar_url for userID.

### `func (Repo) DeleteAvatar`

DeleteAvatar reads the current avatar_url, sets it to NULL, and returns the
old URL so the caller can delete the storage object. Returns ("", nil) when
no avatar was set.

### `func (Repo) AddSkill`

─── Skills ───────────────────────────────────────────────────────────────────

AddSkill appends a new skill into user_profiles.skills for userID,
creating the profile row if none exists yet.
Returns ErrConflict when a skill with the same name (case-insensitive)
already exists.

### `func (Repo) RemoveSkill`

RemoveSkill deletes a skill by id from user_profiles.skills, scoped to
userID. Returns ErrNotFound when the skill does not exist.

### `func (Repo) UpsertSocialLinks`

─── Social Links ─────────────────────────────────────────────────────────────

UpsertSocialLinks upserts all three social link columns for userID.
All three columns are always written (caller passes nil for unset fields).
The tx parameter is non-nil when operating inside a larger transaction.

### `func (Repo) GetBySlug`

─── GetBySlug / SlugExists ───────────────────────────────────────────────────

GetBySlug returns the full profile for the given profile_slug.
Returns ErrNotFound when the slug does not exist.

### `func (Repo) SlugExists`

SlugExists returns true when the given slug is already taken by any user.

### `func nilOrSlice`

─── helpers ─────────────────────────────────────────────────────────────────

nilOrSlice dereferences p if non-nil so pgx sees a []string instead of a
*[]string nil pointer (which it would encode as an empty array, not NULL).

### `func nilOrBytes`

nilOrBytes returns nil when the byte slice is empty so that COALESCE in the
upsert preserves the existing JSONB value instead of overwriting with NULL.

### `func (Repo) getOldAvatarURL`

getOldAvatarURL returns the current avatar_url for userID without modifying it.
Returns ("", nil) when the user has no avatar set.

### `func (Repo) txUpdateWithLinks`

txUpdateWithLinks runs UpsertProfile and UpsertSocialLinks inside a single
transaction and, if a slug was generated, sets it afterwards.

Slug upsert happens outside the tx for simplicity (no foreign-key coupling).
The profile row already exists after UpsertProfile above, so this
update-only path is safe.

### `func (Repo) IsActiveOrgMember`

IsActiveOrgMember reports whether userID is an active member of orgID.

## repo_overview.go

### `func (Repo) GetDifficultyBreakdown`

─── GetDifficultyBreakdown ────────────────────────────────────────────────────

GetDifficultyBreakdown returns solved/total counts per question difficulty
(zero-filled for every level in QuestionDifficultyLevels, even when the user
has solved nothing at that level) plus the count of questions the user has
attempted but never solved ("attempting").

### `func (Repo) GetSubmissionCalendar`

─── GetSubmissionCalendar ──────────────────────────────────────────────────────

GetSubmissionCalendar returns one entry per active day in the trailing 365
days, ordered ascending by date, with the count of attempts submitted or
finalized that day.

### `func (Repo) GetLanguageBreakdown`

─── GetLanguageBreakdown ───────────────────────────────────────────────────────

GetLanguageBreakdown returns the count of distinct questions the user has
solved with an accepted (status = 'passed') coding submission, grouped by
submission language and ordered by solved count descending. A question
solved in more than one language is counted once per language, matching
the accepted-submission-per-language convention used by coding platforms.

### `func (Repo) GetRecentActivity`

─── GetRecentActivity ──────────────────────────────────────────────────────────

GetRecentActivity returns the user's most recent assessment attempts,
newest first, joined to the assessment title.

## resume.go

### `const maxResumeBytes, maxResumeTextChars, resumeMaxTokens, ...`

5 MB

bounds the prompt size (and cost) for one parse

### `type ResumeExtract`

ResumeExtract is the profile data the model reads from an uploaded resume.
Unknown model fields are dropped by the decode, so only these reach the client.

### `func (Service) ParseResume`

ParseResume extracts the resume's text and asks the configured model for the
profile fields. The model sees only the extracted text, never the raw PDF.

### `func (Handler) HandleParseResume`

HandleParseResume accepts a PDF upload and returns the extracted profile
fields. Nothing is saved; the client reviews the result and applies it.

## routes.go

### `type ProfileHandler`

ProfileHandler is the top-level entry point for the profile domain.
It wires the full dependency graph and exposes route registration methods.

### `func New`

New constructs the profile stack: Repo → Service → Handler. certsRepo is
shared (read-only here) so the public profile can list a learner's earned
certificates without a second query path into the certificates domain.

### `func (ProfileHandler) RegisterRoutes`

RegisterRoutes mounts the authenticated profile routes. perms resolves
whether a caller may read another member's profile.
Must be called inside a group that already has RequireAuth + RequireCSRF applied.

### `func (ProfileHandler) RegisterPublicRoutes`

RegisterPublicRoutes mounts the unauthenticated profile routes.
Must be called on the root router, outside the RequireAuth group.

## service.go

### `imports`

register PNG decoder

### `const maxAvatarBytes, avatarOutputSize, avatarKeyPrefix`

5 MB

### `type Service`

Service implements the profile domain business logic.

### `func NewService`

NewService constructs a Service. certsRepo backs the public profile's
certificate list — read-only here, same shared-repo pattern as
systemdesign.NewService's coursesRepo dependency. aiProvider backs resume
import; the router passes the quota-wrapped provider.

### `func (Service) GetMyProfile`

─── GetMyProfile ─────────────────────────────────────────────────────────────

GetMyProfile returns the full private profile for userID, including skills,
social links, stats, and a computed completion score.

### `var ErrInvalidLastPage`

─── last page ────────────────────────────────────────────────────────────────

ErrInvalidLastPage is returned for a path that is not a same-origin app path.

### `func validLastPage`

validLastPage accepts only a same-site absolute path — no scheme-relative
"//host", no backslashes or line breaks, at most 512 bytes. Mirrors the
user_profiles_last_page_check DB constraint.

### `func (Service) UpdateProfile`

─── UpdateProfile ────────────────────────────────────────────────────────────

UpdateProfile validates input, writes the profile (and optionally social
links) inside a transaction when social link fields are present, then returns
the refreshed profile.

When display_name is being set, derive and persist the slug first.

Write profile + social links atomically inside a transaction.

### `func (Service) UploadAvatar`

─── UploadAvatar ─────────────────────────────────────────────────────────────

UploadAvatar reads, validates, resizes, and uploads an avatar image.
Replaces any existing avatar in storage. Returns the new public URL.

Read into memory (bounded by maxAvatarBytes + 1 to catch oversized uploads).

Detect MIME type from the first 512 bytes.

Generate a unique key.

WebP images cannot be decoded by the standard library — upload the validated
bytes as-is without resizing. JPEG and PNG are normalised to a square JPEG.

Decode the image.

Center-crop to a square first so non-square photos aren't stretched,
then resize to avatarOutputSize x avatarOutputSize.

Encode as JPEG at quality 85.

Delete old avatar from storage (fire-and-forget if it fails — old object stays).

Upload to storage.

Persist new URL.

Best-effort delete the just-uploaded object to avoid orphans.

Remove old object from storage after the DB is updated.

### `func (Service) DeleteAvatar`

─── DeleteAvatar ─────────────────────────────────────────────────────────────

DeleteAvatar removes the user's avatar from both storage and the DB.

### `func (Service) AddSkill`

─── Skills ───────────────────────────────────────────────────────────────────

AddSkill validates and adds a skill to the user's profile.

### `func (Service) RemoveSkill`

RemoveSkill deletes a skill by ID from the user's profile.

### `func (Service) GetMyOverview`

─── GetMyOverview ────────────────────────────────────────────────────────────

GetMyOverview assembles the LeetCode-style profile overview payload:
solved-by-difficulty breakdown, a trailing-365-day submission activity
calendar, and recent activity. ActiveDays, MaxStreak, and TotalSubmissions
are derived in Go from the calendar rather than in SQL.

### `func calendarStreak`

calendarStreak computes active-day count, longest consecutive-day streak,
and total submission count from an ascending-by-date calendar slice.

### `func (Service) GetPublicProfile`

─── Public profile ───────────────────────────────────────────────────────────

GetPublicProfile returns the public-facing profile for the given slug.
Returns ErrNotFound when public_enabled is false (hides existence).

Social links are always public contact info when present.

Certificates are always shown when present — each one is already
independently public via its own cert_uuid verification link, so
listing them here leaks nothing a privacy flag would meaningfully gate.

### `func (Service) GetUserProfile`

─── GetUserProfile ───────────────────────────────────────────────────────────

GetUserProfile returns the full profile for targetUserID. The requester must
be the target themselves or hold admin.manage_members
(canViewMembers, resolved by the handler) in orgID — the requester's org —
with the target an active member of it.

Same answer as a missing user so org admins cannot probe other tenants.

### `func computeCompletion`

─── computeCompletion ────────────────────────────────────────────────────────

computeCompletion scores the profile 0–100 based on filled-in sections.

  - Avatar:          10 pts
  - Bio:             10 pts
  - Skills ≥ 1:      10 pts;  Skills ≥ 3: +15 pts (25 total)
  - LearningGoal:    25 pts
  - TopicsInterest:  20 pts
  - SocialLinks:     10 pts

### `func (Service) generateSlug`

─── generateSlug ─────────────────────────────────────────────────────────────

generateSlug derives a unique URL-safe slug from displayName.
Tries slug, slug-2, ..., slug-10 before appending a random suffix.

Try the base slug first.

Try base-2 through base-10.

All collide — append random suffix.

### `func extractMinioKey`

─── extractMinioKey ─────────────────────────────────────────────────────────

extractMinioKey derives the object key from a public MinIO URL.
e.g. "http://minio:9000/mindforge/avatars/abc.jpg" → "avatars/abc.jpg"

Path is /<bucket>/<key>; strip the leading "/" and the bucket segment.

### `func cropToSquare`

─── cropToSquare ────────────────────────────────────────────────────────────

cropToSquare returns the largest centered square crop of src. Cropping
(instead of stretching) preserves the subject's proportions when the
source image isn't already square.

### `func resizeNearest`

─── resizeNearest ───────────────────────────────────────────────────────────

resizeNearest scales src to dstW×dstH using nearest-neighbor interpolation.
Uses only the standard library image/draw package.

No resize needed — draw into an RGBA to normalise the format.

### `func validateProfileInput`

─── validateProfileInput ────────────────────────────────────────────────────

### `top of file`

─── helpers ─────────────────────────────────────────────────────────────────

## upload_test.go

### `func TestHandleUploadAvatarRejectsOversizedBody`

An avatar body larger than the cap must be refused before the service (nil
here, so any write would panic) is reached.

The MaxBytesReader failure must surface as 413 "Avatar must be under 5 MB.".

## user_profile_db_test.go

### `func TestHandleGetUserProfile_MemberPermission`

Reading another member's full profile needs admin.manage_members in the
caller's org: owner and admin (both tenant_admin) pass, instructor and
mentor stay denied as under the old admin-only rule, and a cross-org target
is a 404 so admins cannot probe other tenants.

platform_role grants nothing here: a super_admin who is only a learner
in the org is denied like any learner (no platform-wide bypass).
