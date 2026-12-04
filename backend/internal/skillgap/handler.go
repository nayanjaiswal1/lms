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
	"github.com/mindforge/backend/internal/practice"
	"github.com/nayanjaiswal1/kit/httputil"
)

var goalPattern = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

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

func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, practice.PermUse)).Get("/api/me/skill-gap", h.Get)
}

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

func gapItem(t Target, e Evidence) (Item, bool) {
	cur, conf := Assess(e.Correct, e.Total)
	gap := int(t.Level - cur)
	if gap <= 0 {
		return Item{}, false
	}
	return Item{Skill: t.Skill, Current: cur.String(), Target: t.Level.String(), Gap: gap, Confidence: conf, Evidence: e.Total, Resources: []Resource{}}, true
}

func sortItems(items []Item) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Gap != items[j].Gap {
			return items[i].Gap > items[j].Gap
		}
		return items[i].Skill < items[j].Skill
	})
}
