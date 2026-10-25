package onboarding

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
)

type Handler struct {
	pool *pgxpool.Pool
}

// NewHandler constructs an onboarding Handler.
func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{pool: pool}
}

// ─── request / response types ─────────────────────────────────────────────────

// saveRequest covers both onboarding-wizard fields and personalization prefs.
// All fields are optional; only non-nil fields are written.
type saveRequest struct {
	// Onboarding wizard (v1)
	Timeline        *string `json:"timeline"`
	ExperienceLevel *string `json:"experience_level"`
	RoleIntent      *string `json:"role_intent"`
	Completed       bool    `json:"completed"`

	// Onboarding wizard (v2)
	LearningGoal         *string   `json:"learning_goal"`
	JobTitle             *string   `json:"job_title"`
	TopicsInterest       *[]string `json:"topics_interest"`
	WeeklyTimeCommitment *string   `json:"weekly_time_commitment"`
	SkillLevel           *string   `json:"skill_level"`
	Industry             *string   `json:"industry"`
	CareerGoal           *string   `json:"career_goal"`

	// Personalization
	UITheme       *string          `json:"ui_theme"`
	UIDensity     *string          `json:"ui_density"`
	UIAccent      *string          `json:"ui_accent"`
	UINav         *string          `json:"ui_nav"`
	UIFontSize    *int16           `json:"ui_font_size"`
	UIFont        *string          `json:"ui_font"`
	UILeading     *string          `json:"ui_leading"`
	UIRadius      *string          `json:"ui_radius"`
	UIMotion      *string          `json:"ui_motion"`
	Language      *string          `json:"language"`
	Timezone      *string          `json:"timezone"`
	WeeklyGoalHrs *int16           `json:"weekly_goal_hrs"`
	Notifications *json.RawMessage `json:"notifications"`
	Meta          *json.RawMessage `json:"meta"`
}

// profileResponse is the full user profile returned by GET /api/user/onboarding.
type profileResponse struct {
	UserID string `json:"user_id"`

	// Onboarding wizard (v1)
	Timeline        *string    `json:"timeline"`
	ExperienceLevel *string    `json:"experience_level"`
	RoleIntent      *string    `json:"role_intent"`
	CompletedAt     *time.Time `json:"completed_at"`

	// Onboarding wizard (v2)
	LearningGoal         *string   `json:"learning_goal"`
	JobTitle             *string   `json:"job_title"`
	TopicsInterest       *[]string `json:"topics_interest"`
	WeeklyTimeCommitment *string   `json:"weekly_time_commitment"`
	SkillLevel           *string   `json:"skill_level"`
	Industry             *string   `json:"industry"`
	CareerGoal           *string   `json:"career_goal"`

	// Personalization
	UITheme       *string          `json:"ui_theme"`
	UIDensity     *string          `json:"ui_density"`
	UIAccent      *string          `json:"ui_accent"`
	UINav         *string          `json:"ui_nav"`
	UIFontSize    *int16           `json:"ui_font_size"`
	UIFont        *string          `json:"ui_font"`
	UILeading     *string          `json:"ui_leading"`
	UIRadius      *string          `json:"ui_radius"`
	UIMotion      *string          `json:"ui_motion"`
	Language      *string          `json:"language"`
	Timezone      *string          `json:"timezone"`
	WeeklyGoalHrs *int16           `json:"weekly_goal_hrs"`
	Notifications *json.RawMessage `json:"notifications"`
	Meta          *json.RawMessage `json:"meta"`
}

// ─── HandleSave ───────────────────────────────────────────────────────────────

// HandleSave upserts the profile for the authenticated user.
// Any non-nil field overwrites the stored value; omitted fields are preserved.
// Send completed=true to finalize the onboarding wizard.
func (h *Handler) HandleSave(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	var req saveRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	if req.UITheme != nil {
		switch *req.UITheme {
		case "light", "dark", "system":
		default:
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
				"ui_theme": "Must be one of: light, dark, system.",
			})
			return
		}
	}

	if errs := validateAppearance(req); len(errs) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, errs)
		return
	}

	if req.WeeklyGoalHrs != nil && (*req.WeeklyGoalHrs < 1 || *req.WeeklyGoalHrs > 168) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"weekly_goal_hrs": "Must be between 1 and 168.",
		})
		return
	}

	var completedAt *time.Time
	if req.Completed {
		now := time.Now()
		completedAt = &now
	}

	if _, err := h.pool.Exec(r.Context(),
		`INSERT INTO user_profiles
		   (user_id, timeline, experience_level, role_intent, completed_at,
		    learning_goal, job_title, topics_interest, weekly_time_commitment, skill_level,
		    industry, career_goal,
		    ui_theme, language, timezone, weekly_goal_hrs, notifications, meta, ui_prefs)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19::jsonb)
		 ON CONFLICT (user_id) DO UPDATE SET
		   timeline              = COALESCE($2,  user_profiles.timeline),
		   experience_level      = COALESCE($3,  user_profiles.experience_level),
		   role_intent           = COALESCE($4,  user_profiles.role_intent),
		   completed_at          = COALESCE($5,  user_profiles.completed_at),
		   learning_goal         = COALESCE($6,  user_profiles.learning_goal),
		   job_title             = COALESCE($7,  user_profiles.job_title),
		   topics_interest       = COALESCE($8,  user_profiles.topics_interest),
		   weekly_time_commitment = COALESCE($9, user_profiles.weekly_time_commitment),
		   skill_level           = COALESCE($10, user_profiles.skill_level),
		   industry              = COALESCE($11, user_profiles.industry),
		   career_goal           = COALESCE($12, user_profiles.career_goal),
		   ui_theme              = COALESCE($13, user_profiles.ui_theme),
		   language              = COALESCE($14, user_profiles.language),
		   timezone              = COALESCE($15, user_profiles.timezone),
		   weekly_goal_hrs       = COALESCE($16, user_profiles.weekly_goal_hrs),
		   notifications         = COALESCE($17, user_profiles.notifications),
		   meta                  = COALESCE($18, user_profiles.meta),
		   ui_prefs              = user_profiles.ui_prefs || $19::jsonb`,
		claims.UserID,
		req.Timeline,
		req.ExperienceLevel,
		req.RoleIntent,
		completedAt,
		req.LearningGoal,
		req.JobTitle,
		req.TopicsInterest,
		req.WeeklyTimeCommitment,
		req.SkillLevel,
		req.Industry,
		req.CareerGoal,
		req.UITheme,
		req.Language,
		req.Timezone,
		req.WeeklyGoalHrs,
		req.Notifications,
		req.Meta,
		appearancePatch(req),
	); err != nil {
		slog.Error("onboarding: save upsert", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to save profile.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "Saved."})
}

// ─── HandleGet ────────────────────────────────────────────────────────────────

// HandleGet returns the full personalization + onboarding profile.
// Returns a zero-value profile (all nulls) if none has been saved yet.
func (h *Handler) HandleGet(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	p := profileResponse{UserID: claims.UserID}
	var uiPrefs []byte

	err := h.pool.QueryRow(r.Context(),
		`SELECT timeline, experience_level, role_intent, completed_at,
		        learning_goal, job_title, topics_interest, weekly_time_commitment, skill_level,
		        industry, career_goal,
		        ui_theme, language, timezone, weekly_goal_hrs, notifications, meta, ui_prefs
		 FROM user_profiles
		 WHERE user_id = $1`,
		claims.UserID,
	).Scan(
		&p.Timeline, &p.ExperienceLevel, &p.RoleIntent, &p.CompletedAt,
		&p.LearningGoal, &p.JobTitle, &p.TopicsInterest, &p.WeeklyTimeCommitment, &p.SkillLevel,
		&p.Industry, &p.CareerGoal,
		&p.UITheme, &p.Language, &p.Timezone, &p.WeeklyGoalHrs,
		&p.Notifications, &p.Meta, &uiPrefs,
	)
	if err != nil {
		// No profile row yet — return the zero-value profile (all nulls)
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"profile": p})
		return
	}

	applyAppearance(&p, uiPrefs)
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"profile": p})
}

// ─── Appearance validation ────────────────────────────────────────────────────

var accentHex = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// appearanceChoices are the allowed values of each text appearance field; the
// jsonb column has no CHECK, so this is the only gate.
var appearanceChoices = map[string][]string{
	"ui_density": {"compact", "comfortable"},
	"ui_nav":     {"sidebar", "top"},
	"ui_font":    {"default", "system", "serif", "mono"},
	"ui_leading": {"tight", "normal", "relaxed"},
	"ui_radius":  {"sharp", "default", "round"},
	"ui_motion":  {"system", "reduced", "full"},
}

// validateAppearance returns a field → message map for every appearance value
// outside its allowed set; empty when all given values are valid.
func validateAppearance(req saveRequest) map[string]string {
	errs := map[string]string{}
	given := map[string]*string{
		"ui_density": req.UIDensity,
		"ui_nav":     req.UINav,
		"ui_font":    req.UIFont,
		"ui_leading": req.UILeading,
		"ui_radius":  req.UIRadius,
		"ui_motion":  req.UIMotion,
	}
	for field, v := range given {
		if v != nil && !slices.Contains(appearanceChoices[field], *v) {
			errs[field] = "Must be one of: " + strings.Join(appearanceChoices[field], ", ") + "."
		}
	}
	// ink and amber are the named accents; anything else must be a custom #rrggbb colour.
	if req.UIAccent != nil && *req.UIAccent != "ink" && *req.UIAccent != "amber" && !accentHex.MatchString(*req.UIAccent) {
		errs["ui_accent"] = "Must be ink, amber or a #rrggbb colour."
	}
	if req.UIFontSize != nil && (*req.UIFontSize < 12 || *req.UIFontSize > 20) {
		errs["ui_font_size"] = "Must be between 12 and 20."
	}
	return errs
}

// storedAppearance is the shape of user_profiles.ui_prefs.
type storedAppearance struct {
	Density  *string `json:"density,omitempty"`
	Accent   *string `json:"accent,omitempty"`
	Nav      *string `json:"nav,omitempty"`
	FontSize *int16  `json:"font_size,omitempty"`
	Font     *string `json:"font,omitempty"`
	Leading  *string `json:"leading,omitempty"`
	Radius   *string `json:"radius,omitempty"`
	Motion   *string `json:"motion,omitempty"`
}

// appearancePatch is the JSON merged into ui_prefs: only the fields the request set.
func appearancePatch(req saveRequest) string {
	b, err := json.Marshal(storedAppearance{
		Density: req.UIDensity, Accent: req.UIAccent, Nav: req.UINav, FontSize: req.UIFontSize,
		Font: req.UIFont, Leading: req.UILeading, Radius: req.UIRadius, Motion: req.UIMotion,
	})
	if err != nil {
		return "{}" // unreachable: plain strings and ints
	}
	return string(b)
}

// applyAppearance fills the response's appearance fields from the stored ui_prefs.
func applyAppearance(p *profileResponse, raw []byte) {
	var a storedAppearance
	if err := json.Unmarshal(raw, &a); err != nil {
		slog.Error("onboarding: decode ui_prefs", "user_id", p.UserID, "error", err)
		return
	}
	p.UIDensity, p.UIAccent, p.UINav, p.UIFontSize = a.Density, a.Accent, a.Nav, a.FontSize
	p.UIFont, p.UILeading, p.UIRadius, p.UIMotion = a.Font, a.Leading, a.Radius, a.Motion
}
