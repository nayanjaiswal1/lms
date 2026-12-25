package courses

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

const (
	maxCaptionBytes = 1 << 20
	maxCaptionLabel = 60
)

var cueTiming = regexp.MustCompile(`^(?:(\d{2,}):)?([0-5]\d):([0-5]\d)\.(\d{3})[ \t]+-->[ \t]+(?:(\d{2,}):)?([0-5]\d):([0-5]\d)\.(\d{3})(?:[ \t].*)?$`)

func cueMillis(parts []string) int {
	n := make([]int, 4)
	for i, p := range parts {
		n[i], _ = strconv.Atoi(p)
	}
	return ((n[0]*60+n[1])*60+n[2])*1000 + n[3]
}

func normalizeVTT(raw string) (string, error) {
	invalid := func(msg string) (string, error) { return "", ValidationError{Field: "content", Message: msg} }
	if len(raw) > maxCaptionBytes {
		return invalid("Captions must be 1 MB or smaller.")
	}
	if !utf8.ValidString(raw) || strings.ContainsRune(raw, 0) {
		return invalid("Save the caption file as UTF-8 text.")
	}
	body := strings.TrimPrefix(raw, "\uFEFF")
	body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(body, "\n")
	if head := lines[0]; head != "WEBVTT" && !strings.HasPrefix(head, "WEBVTT ") && !strings.HasPrefix(head, "WEBVTT\t") {
		return invalid("This is not a WebVTT file: the first line must be WEBVTT.")
	}
	cues := 0
	for i, line := range lines {
		if !strings.Contains(line, "-->") {
			continue
		}
		m := cueTiming.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			return invalid(fmt.Sprintf("Line %d has a broken cue time. Use 00:01.000 --> 00:04.000.", i+1))
		}
		if cueMillis(m[5:9]) <= cueMillis(m[1:5]) {
			return invalid(fmt.Sprintf("Line %d: the cue ends before it starts.", i+1))
		}
		cues++
	}
	if cues == 0 {
		return invalid("The file has no caption cues.")
	}
	return body, nil
}

func (s *Service) captionKey(ctx context.Context, orgID, moduleID, language string) (string, error) {
	if !localePattern.MatchString(language) {
		return "", ValidationError{Field: "language", Message: "Language must look like en, hi or pt-BR."}
	}
	m, err := s.videoModule(ctx, orgID, moduleID)
	if err != nil {
		return "", err
	}
	if !isManagedVideo(m) {
		return "", ValidationError{Field: "language", Message: "Upload the video first, then add captions."}
	}
	return *m.StorageKey, nil
}

func (s *Service) SaveCaption(ctx context.Context, orgID, moduleID string, c VideoCaption, content string) error {
	c.Label = strings.TrimSpace(c.Label)
	if c.Label == "" || utf8.RuneCountInString(c.Label) > maxCaptionLabel {
		return ValidationError{Field: "label", Message: "Label is required and can have up to 60 characters."}
	}
	body, err := normalizeVTT(content)
	if err != nil {
		return err
	}
	key, err := s.captionKey(ctx, orgID, moduleID, c.Language)
	if err != nil {
		return fmt.Errorf("courses.SaveCaption: %w", err)
	}
	return s.repo.upsertCaption(ctx, key, c, body)
}

func (s *Service) DeleteCaption(ctx context.Context, orgID, moduleID, language string) error {
	key, err := s.captionKey(ctx, orgID, moduleID, language)
	if err != nil {
		return fmt.Errorf("courses.DeleteCaption: %w", err)
	}
	return s.repo.deleteCaption(ctx, key, language)
}

func (s *Service) CaptionBody(ctx context.Context, orgID, userID, moduleID, language string) (string, error) {
	m, err := s.checkEnrolled(ctx, orgID, userID, moduleID)
	if errors.Is(err, ErrForbidden) {
		staff, staffErr := s.repo.IsOrgStaff(ctx, orgID, userID)
		if staffErr != nil {
			return "", fmt.Errorf("courses.CaptionBody: %w", staffErr)
		}
		if staff {
			m, err = s.repo.GetModule(ctx, orgID, moduleID)
		}
	}
	if err != nil {
		return "", fmt.Errorf("courses.CaptionBody: %w", err)
	}
	if !isManagedVideo(m) {
		return "", ErrNotFound
	}
	return s.repo.captionBody(ctx, *m.StorageKey, language)
}

func (r *Repo) listCaptions(ctx context.Context, key string) ([]VideoCaption, error) {
	rows, err := r.pool.Query(ctx, `SELECT language, label FROM lesson_captions WHERE storage_key = $1 ORDER BY language`, key)
	if err != nil {
		return nil, fmt.Errorf("courses: list captions: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[VideoCaption])
	if err != nil {
		return nil, fmt.Errorf("courses: list captions: %w", err)
	}
	return out, nil
}

func (r *Repo) upsertCaption(ctx context.Context, key string, c VideoCaption, body string) error {
	tag, err := r.pool.Exec(ctx,
		`INSERT INTO lesson_captions (storage_key, language, label, body)
		 SELECT storage_key, $2, $3, $4 FROM lesson_videos WHERE storage_key = $1
		 ON CONFLICT (storage_key, language) DO UPDATE SET label = EXCLUDED.label, body = EXCLUDED.body, updated_at = now()`,
		key, c.Language, c.Label, body)
	if err != nil {
		return fmt.Errorf("courses: save caption: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) deleteCaption(ctx context.Context, key, language string) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM lesson_captions WHERE storage_key = $1 AND language = $2`, key, language); err != nil {
		return fmt.Errorf("courses: delete caption: %w", err)
	}
	return nil
}

func (r *Repo) captionBody(ctx context.Context, key, language string) (string, error) {
	var body string
	err := r.pool.QueryRow(ctx, `SELECT body FROM lesson_captions WHERE storage_key = $1 AND language = $2`, key, language).Scan(&body)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("courses: caption body: %w", err)
	}
	return body, nil
}
