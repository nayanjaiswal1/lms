package courses

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	maxImportRows    = 500
	maxImportTitle   = 200
	maxImportMinutes = 1440
)

var importColumns = []string{"section", "title", "content", "estimated_minutes", "is_free_preview"}

type ImportLesson struct {
	Section          string `json:"section"`
	Title            string `json:"title"`
	Content          string `json:"content"`
	EstimatedMinutes *int   `json:"estimated_minutes"`
	IsFreePreview    bool   `json:"is_free_preview"`
}

type ImportRowError struct {
	Row     int    `json:"row"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ImportResult struct {
	Lessons     int              `json:"lessons"`
	NewSections []string         `json:"new_sections"`
	Errors      []ImportRowError `json:"errors"`
	Imported    bool             `json:"imported"`
}

func parseLessonImport(format, content string) ([]ImportLesson, []ImportRowError, error) {
	if format == "json" {
		var lessons []ImportLesson
		dec := json.NewDecoder(strings.NewReader(content))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&lessons); err != nil {
			return nil, nil, ValidationError{Field: "content", Message: "This is not a valid JSON list of lessons: " + err.Error()}
		}
		return lessons, checkLessons(lessons, 1), nil
	}
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(content, "\ufeff")))
	header, err := r.Read()
	if err != nil {
		return nil, nil, ValidationError{Field: "content", Message: "The file needs a header row: " + strings.Join(importColumns, ", ") + "."}
	}
	at := map[string]int{}
	for i, name := range header {
		name = strings.ToLower(strings.TrimSpace(name))
		if !slices.Contains(importColumns, name) {
			return nil, nil, ValidationError{Field: "content", Message: fmt.Sprintf("Unknown column %q. Use: %s.", name, strings.Join(importColumns, ", "))}
		}
		at[name] = i
	}
	for _, name := range importColumns[:3] {
		if _, ok := at[name]; !ok {
			return nil, nil, ValidationError{Field: "content", Message: fmt.Sprintf("The column %q is missing.", name)}
		}
	}
	lessons, errs := []ImportLesson{}, []ImportRowError{}
	for {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		row := len(lessons) + 2
		if err != nil {
			errs = append(errs, ImportRowError{Row: row, Field: "row", Message: "This row can't be read: " + err.Error()})
			if !errors.Is(err, csv.ErrFieldCount) {
				break
			}
			lessons = append(lessons, ImportLesson{Section: "-", Title: "-", Content: "-"})
			continue
		}
		cell := func(name string) string {
			if i, ok := at[name]; ok {
				return strings.TrimSpace(record[i])
			}
			return ""
		}
		l := ImportLesson{Section: cell("section"), Title: cell("title"), Content: cell("content")}
		if v := cell("estimated_minutes"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				errs = append(errs, ImportRowError{Row: row, Field: "estimated_minutes", Message: "Use a whole number."})
			} else {
				l.EstimatedMinutes = &n
			}
		}
		if v := cell("is_free_preview"); v != "" {
			free, err := strconv.ParseBool(strings.ToLower(v))
			if err != nil {
				errs = append(errs, ImportRowError{Row: row, Field: "is_free_preview", Message: "Use true or false."})
			}
			l.IsFreePreview = free
		}
		lessons = append(lessons, l)
	}
	errs = append(errs, checkLessons(lessons, 2)...)
	slices.SortStableFunc(errs, func(a, b ImportRowError) int { return a.Row - b.Row })
	return lessons, errs, nil
}

func checkLessons(lessons []ImportLesson, firstRow int) []ImportRowError {
	errs := []ImportRowError{}
	seen := map[string]int{}
	for i := range lessons {
		l := &lessons[i]
		row := i + firstRow
		l.Section, l.Title, l.Content = strings.TrimSpace(l.Section), strings.TrimSpace(l.Title), strings.TrimSpace(l.Content)
		add := func(field, message string) {
			errs = append(errs, ImportRowError{Row: row, Field: field, Message: message})
		}
		if n := utf8.RuneCountInString(l.Section); n < 1 || n > maxImportTitle {
			add("section", "Use 1 to 200 characters.")
		}
		if n := utf8.RuneCountInString(l.Title); n < 1 || n > maxImportTitle {
			add("title", "Use 1 to 200 characters.")
		}
		if l.Content == "" {
			add("content", "The lesson text is empty.")
		}
		if l.EstimatedMinutes != nil && (*l.EstimatedMinutes < 1 || *l.EstimatedMinutes > maxImportMinutes) {
			add("estimated_minutes", "Use 1 to 1440 minutes.")
		}
		key := strings.ToLower(l.Section + "\x00" + l.Title)
		if first, dup := seen[key]; dup && l.Title != "-" {
			add("title", fmt.Sprintf("Row %d has the same section and title.", first))
		} else {
			seen[key] = row
		}
	}
	return errs
}

func (r *Repo) ImportLessons(ctx context.Context, orgID, courseID string, lessons []ImportLesson, save bool) (ImportResult, error) {
	var out ImportResult
	err := r.tx(ctx, func(tx pgx.Tx) error {
		var err error
		out, err = ImportLessonsTx(ctx, tx, orgID, courseID, lessons, save)
		return err
	})
	return out, err
}

func ImportLessonsTx(ctx context.Context, tx pgx.Tx, orgID, courseID string, lessons []ImportLesson, save bool) (ImportResult, error) {
	out := ImportResult{Lessons: len(lessons), NewSections: []string{}, Errors: []ImportRowError{}}
	err := func() error {
		var source string
		err := tx.QueryRow(ctx, `SELECT source FROM courses WHERE id = $1 AND org_id = $2 FOR UPDATE`, courseID, orgID).Scan(&source)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("courses: lock course for import: %w", err)
		}
		if source == "bundle" {
			return ValidationError{Field: "content", Message: "This course is published from a content bundle, so edit it there."}
		}
		rows, err := tx.Query(ctx, `SELECT lower(title), id::text FROM course_sections WHERE course_id = $1 ORDER BY position DESC`, courseID)
		if err != nil {
			return fmt.Errorf("courses: import sections: %w", err)
		}
		sections := map[string]string{}
		var title, id string
		if _, err := pgx.ForEachRow(rows, []any{&title, &id}, func() error { sections[title] = id; return nil }); err != nil {
			return fmt.Errorf("courses: import section rows: %w", err)
		}
		for _, l := range lessons {
			key := strings.ToLower(l.Section)
			if _, ok := sections[key]; !ok {
				out.NewSections = append(out.NewSections, l.Section)
				sections[key] = ""
				if save {
					if err := tx.QueryRow(ctx, `INSERT INTO course_sections (course_id, title, position)
						SELECT $1, $2, COALESCE(max(position), -1) + 1 FROM course_sections WHERE course_id = $1 RETURNING id::text`,
						courseID, l.Section).Scan(&id); err != nil {
						return fmt.Errorf("courses: import section: %w", err)
					}
					sections[key] = id
				}
			}
			if !save {
				continue
			}
			if _, err := tx.Exec(ctx,
				`INSERT INTO course_modules (course_id, section_id, title, type, position, is_free_preview, content_body, estimated_minutes)
				 SELECT $1, $2, $3, 'notes', COALESCE(max(position), -1) + 1, $4, $5, $6 FROM course_modules WHERE section_id = $2`,
				courseID, sections[key], l.Title, l.IsFreePreview, l.Content, l.EstimatedMinutes); err != nil {
				return fmt.Errorf("courses: import lesson: %w", err)
			}
		}
		out.Imported = save
		return nil
	}()
	return out, err
}

func (h *Handler) ImportLessons(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Format  string `json:"format"`
		Content string `json:"content"`
		DryRun  bool   `json:"dry_run"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Format != "csv" && req.Format != "json" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"format": "Use csv or json."})
		return
	}
	lessons, rowErrors, err := parseLessonImport(req.Format, req.Content)
	if err == nil && len(lessons) == 0 && len(rowErrors) == 0 {
		err = ValidationError{Field: "content", Message: "There are no lessons in this file."}
	}
	if err == nil && len(lessons) > maxImportRows {
		err = ValidationError{Field: "content", Message: "Import up to 500 lessons at a time."}
	}
	if err != nil {
		writeDomainError(w, err)
		return
	}
	courseID := httputil.URLParam(r, "courseID")
	save := !req.DryRun && len(rowErrors) == 0
	result, err := h.repo.ImportLessons(r.Context(), claims.OrgID, courseID, lessons, save)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	result.Errors = rowErrors
	if save {
		h.recordAudit(r, claims.OrgID, claims.UserID, "course.lessons_imported", "course", courseID)
	}
	httputil.WriteJSON(w, http.StatusOK, result)
}
