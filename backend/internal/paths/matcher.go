package paths

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const matchThreshold = 0.3

type itemDraft struct {
	Title            string
	Description      *string
	GroupPath        []string
	ItemType         string
	ResourceType     *string
	ResourceID       *string
	EstimatedMinutes *int

	DayOffset *int
}

type roadmapTree struct {
	Items     []itemDraft
	GroupMeta map[string]GroupMeta

	Title string
}

type generatedRoadmap struct {
	Title  string           `json:"title"`
	Phases []generatedPhase `json:"phases"`
}

type generatedPhase struct {
	Title          string               `json:"title"`
	Description    string               `json:"description"`
	EstimatedWeeks int                  `json:"estimated_weeks"`
	Milestones     []generatedMilestone `json:"milestones"`
}

type generatedMilestone struct {
	Title          string            `json:"title"`
	Description    string            `json:"description"`
	EstimatedHours int               `json:"estimated_hours"`
	Modules        []generatedModule `json:"modules"`
}

type generatedModule struct {
	Title            string `json:"title"`
	Description      string `json:"description"`
	ModuleType       string `json:"module_type"`
	EstimatedMinutes int    `json:"estimated_minutes"`

	Day int `json:"day"`
}

var validItemTypes = map[string]bool{
	ItemTypeCourse:     true,
	ItemTypeLab:        true,
	ItemTypeDSAProblem: true,
	ItemTypeProject:    true,
	ItemTypeReading:    true,
	ItemTypeQuiz:       true,
}

func groupKey(path ...string) string { return strings.Join(path, "/") }

func groupTitle(raw string, used map[string]bool, fallback string) string {
	t := strings.TrimSpace(strings.ReplaceAll(truncate(raw, 200), "/", "-"))
	if t == "" {
		t = fallback
	}
	base := t
	for n := 2; used[t]; n++ {
		t = fmt.Sprintf("%s (%d)", base, n)
	}
	used[t] = true
	return t
}

const (
	maxGeneratedItems    = 200
	maxGeneratedDescLen  = 1000
	maxGeneratedTitleLen = 80
)

var ErrGeneratedInvalid = errors.New("paths: invalid AI roadmap")

func optDesc(s string) *string {
	return optText(truncate(strings.TrimSpace(s), maxGeneratedDescLen))
}

func optText(s string) *string {
	if s = strings.TrimSpace(s); s == "" {
		return nil
	}
	return &s
}

func dayOffsetOf(day int) *int {
	if day < 1 || day > maxDurationDays+1 {
		return nil
	}
	d := day - 1
	return &d
}

func optPositive(n int) *int {
	if n <= 0 {
		return nil
	}
	return &n
}

func ParseAndMatchGenerated(ctx context.Context, pool *pgxpool.Pool, orgID *string, raw []byte) (roadmapTree, error) {
	var gen generatedRoadmap
	if err := json.Unmarshal(raw, &gen); err != nil {
		return roadmapTree{}, fmt.Errorf("%w: parse response: %v", ErrGeneratedInvalid, err)
	}
	if len(gen.Phases) == 0 {
		return roadmapTree{}, fmt.Errorf("%w: no phases", ErrGeneratedInvalid)
	}

	t := roadmapTree{GroupMeta: map[string]GroupMeta{}, Title: truncate(strings.TrimSpace(gen.Title), maxGeneratedTitleLen)}
	phaseTitles := map[string]bool{}
	for pi, gp := range gen.Phases {
		phase := groupTitle(gp.Title, phaseTitles, fmt.Sprintf("Phase %d", pi+1))
		t.GroupMeta[groupKey(phase)] = GroupMeta{Description: optDesc(gp.Description), EstimatedWeeks: optPositive(gp.EstimatedWeeks)}

		milestoneTitles := map[string]bool{}
		for mi, gm := range gp.Milestones {
			milestone := groupTitle(gm.Title, milestoneTitles, fmt.Sprintf("Milestone %d", mi+1))
			t.GroupMeta[groupKey(phase, milestone)] = GroupMeta{Description: optDesc(gm.Description), EstimatedHours: optPositive(gm.EstimatedHours)}

			for _, mod := range gm.Modules {
				title := truncate(strings.TrimSpace(mod.Title), 200)
				if title == "" || len(t.Items) >= maxGeneratedItems {
					continue
				}
				itemType := mod.ModuleType
				if !validItemTypes[itemType] {
					itemType = ItemTypeReading
				}
				t.Items = append(t.Items, itemDraft{
					Title:            title,
					Description:      optDesc(mod.Description),
					GroupPath:        []string{phase, milestone},
					ItemType:         itemType,
					EstimatedMinutes: optPositive(mod.EstimatedMinutes),
					DayOffset:        dayOffsetOf(mod.Day),
				})
			}
		}
	}
	if len(t.Items) == 0 {
		return roadmapTree{}, fmt.Errorf("%w: no modules", ErrGeneratedInvalid)
	}
	if err := linkResources(ctx, pool, orgID, t.Items); err != nil {
		return roadmapTree{}, err
	}
	return t, nil
}

func RematchForOrg(ctx context.Context, pool *pgxpool.Pool, orgID *string, t roadmapTree) (roadmapTree, error) {
	items := make([]itemDraft, len(t.Items))
	for i, it := range t.Items {
		it.ResourceType, it.ResourceID = nil, nil
		items[i] = it
	}
	if err := linkResources(ctx, pool, orgID, items); err != nil {
		return roadmapTree{}, err
	}
	return roadmapTree{Items: items, GroupMeta: t.GroupMeta}, nil
}

func linkResources(ctx context.Context, pool *pgxpool.Pool, orgID *string, items []itemDraft) error {
	if pool == nil || orgID == nil || *orgID == "" {
		return nil
	}
	for i := range items {
		resType, resID, err := matchOne(ctx, pool, *orgID, items[i].ItemType, items[i].Title)
		if err != nil {
			return err
		}
		if resType != "" {
			items[i].ResourceType, items[i].ResourceID = &resType, &resID
		}
	}
	return nil
}

func matchOne(ctx context.Context, pool *pgxpool.Pool, orgID, itemType, title string) (string, string, error) {
	var query string
	var resourceType string

	switch itemType {
	case ItemTypeCourse:
		query = `SELECT id FROM courses
		         WHERE status = 'published' AND (is_public OR org_id = $2)
		           AND similarity(title, $1) > $3
		         ORDER BY similarity(title, $1) DESC LIMIT 1`
		resourceType = ResourceTypeCourse
	case ItemTypeLab:
		query = `SELECT id FROM lab_definitions
		         WHERE is_published AND org_id = $2
		           AND similarity(title, $1) > $3
		         ORDER BY similarity(title, $1) DESC LIMIT 1`
		resourceType = ResourceTypeLab
	case ItemTypeDSAProblem:
		query = `SELECT id FROM questions
		         WHERE status = 'active' AND type = 'coding' AND org_id = $2
		           AND similarity(title, $1) > $3
		         ORDER BY similarity(title, $1) DESC LIMIT 1`
		resourceType = ResourceTypeQuestion
	default:

		return "", "", nil
	}

	var id string
	err := pool.QueryRow(ctx, query, title, orgID, matchThreshold).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", nil
		}
		return "", "", fmt.Errorf("paths: match %s %q: %w", itemType, title, err)
	}
	return resourceType, id, nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := max
	for cut > 0 && s[cut]&0xC0 == 0x80 {
		cut--
	}
	return s[:cut]
}
