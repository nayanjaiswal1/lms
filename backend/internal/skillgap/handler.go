package skillgap

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/practice"
)

var goalPattern = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

// defaultRecommendations is the static advice every report carries.
// ponytail: model-generated recommendations (quota-metered) are a follow-up;
// the gap report itself never depends on the AI.
var defaultRecommendations = []string{
	"Focus on your weak areas first",
	"Practice daily coding challenges",
	"Build real-world projects",
}

type Item struct {
	Skill      string     `json:"skill"`
	Current    string     `json:"current"`
	Target     string     `json:"target"`
	Gap        int        `json:"gap"`
	Confidence string     `json:"confidence"`
	Evidence   int        `json:"evidence"`
	Resources  []Resource `json:"resources"`
}

type Report struct {
	Goal            string    `json:"goal"`
	Items           []Item    `json:"items"`
	Recommendations []string  `json:"recommendations"`
	GeneratedAt     time.Time `json:"generated_at"`
}

type Handler struct{ repo *Repo }

func New(pool *pgxpool.Pool) *Handler { return &Handler{repo: NewRepo(pool)} }

// RegisterRoutes mounts GET /api/me/skill-gap, gated on practice.use like the
// other learner-progress reads. The caller applies RequireAuth first.
func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, practice.PermUse)).Get("/api/me/skill-gap", h.Get)
}

// Get handles GET /api/me/skill-gap?goal=web_development. An unknown goal
// yields an empty report, not an error.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	goal := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("goal")))
	if !goalPattern.MatchString(goal) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"goal": "goal is required: lowercase letters, digits and underscores."})
		return
	}
	rep, err := h.report(r.Context(), claims.UserID, claims.OrgID, goal)
	if err != nil {
		httputil.WriteDomainError(w, err, nil, "Something went wrong.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rep)
}

func (h *Handler) report(ctx context.Context, userID, orgID, goal string) (Report, error) {
	rep := Report{Goal: goal, Items: []Item{}, Recommendations: defaultRecommendations, GeneratedAt: time.Now().UTC()}
	targets, err := h.repo.Targets(ctx, orgID, goal)
	if err != nil || len(targets) == 0 {
		return rep, err
	}
	skills := make([]string, len(targets))
	for i, t := range targets {
		skills[i] = t.Skill
	}
	ev, err := h.repo.Evidence(ctx, userID, orgID, skills)
	if err != nil {
		return rep, err
	}
	for _, t := range targets {
		e := ev[t.Skill]
		item, gapped := gapItem(t, e)
		if !gapped {
			continue
		}
		if item.Resources, err = h.repo.Resources(ctx, userID, orgID, t.Skill, t.Level); err != nil {
			return rep, fmt.Errorf("skillgap: report %q: %w", t.Skill, err)
		}
		rep.Items = append(rep.Items, item)
	}
	sortItems(rep.Items)
	return rep, nil
}

// gapItem compares a target with the learner's evidence; ok is false when the
// target is already met (gap <= 0).
func gapItem(t Target, e Evidence) (Item, bool) {
	cur, conf := Assess(e.Correct, e.Total)
	gap := int(t.Level - cur)
	if gap <= 0 {
		return Item{}, false
	}
	return Item{Skill: t.Skill, Current: cur.String(), Target: t.Level.String(), Gap: gap, Confidence: conf, Evidence: e.Total, Resources: []Resource{}}, true
}

// sortItems orders by gap descending, then skill name.
func sortItems(items []Item) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Gap != items[j].Gap {
			return items[i].Gap > items[j].Gap
		}
		return items[i].Skill < items[j].Skill
	})
}
