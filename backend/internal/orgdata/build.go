package orgdata

import (
	"archive/zip"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/httputil"
)

// A table is one file in the export. Every query takes the org id as $1 and
// returns only text columns (timestamps as UTC), so a row is written as-is.
// Credentials, session tokens and password hashes are never selected.
type table struct {
	file  string
	jsonl bool
	query string
}

var exportTables = []table{
	{file: "members.csv", query: `
		SELECT u.id::text, u.email::text, u.name, om.role, om.status, om.joined_at::text, u.last_active_at::text
		FROM org_members om JOIN users u ON u.id = om.user_id
		WHERE om.org_id = $1 ORDER BY om.joined_at, u.id`},
	{file: "groups.csv", query: `
		SELECT g.id::text, g.parent_id::text, g.name, g.slug, g.description, g.level_label, g.status,
		       g.starts_at::text, g.ends_at::text, g.created_at::text
		FROM groups g WHERE g.org_id = $1 ORDER BY g.created_at, g.id`},
	{file: "group_members.csv", query: `
		SELECT gm.group_id::text, g.name, gm.user_id::text, u.email::text, gm.role, gm.is_lead::text, gm.added_at::text
		FROM group_members gm JOIN groups g ON g.id = gm.group_id AND g.org_id = $1
		JOIN users u ON u.id = gm.user_id ORDER BY gm.group_id, gm.user_id`},
	{file: "enrollments.csv", query: `
		SELECT e.id::text, e.user_id::text, u.email::text, e.course_id::text, c.title, e.enrolled_at::text, e.completed_at::text
		FROM enrollments e JOIN courses c ON c.id = e.course_id AND c.org_id = $1
		JOIN users u ON u.id = e.user_id ORDER BY e.enrolled_at, e.id`},
	{file: "module_progress.csv", query: `
		SELECT mp.user_id::text, u.email::text, mp.course_id::text, mp.module_id::text, cm.title, mp.status,
		       mp.completed_at::text, mp.updated_at::text
		FROM module_progress mp JOIN courses c ON c.id = mp.course_id AND c.org_id = $1
		JOIN course_modules cm ON cm.id = mp.module_id
		JOIN users u ON u.id = mp.user_id ORDER BY mp.course_id, mp.user_id, mp.module_id`},
	{file: "assessment_results.csv", query: `
		SELECT a.id::text, a.assessment_id::text, s.title, a.user_id::text, u.email::text, a.attempt_number::text, a.status,
		       a.started_at::text, a.submitted_at::text, a.score::text, a.max_score::text, a.percentage::text,
		       a.passed::text, a.duration_seconds::text, a.anonymous_identity::text
		FROM assessment_attempts a JOIN assessments s ON s.id = a.assessment_id AND s.org_id = $1
		LEFT JOIN users u ON u.id = a.user_id
		WHERE a.org_id = $1 ORDER BY a.created_at, a.id`},
	{file: "content/courses.jsonl", jsonl: true, query: `
		SELECT to_jsonb(c)::text FROM courses c WHERE c.org_id = $1 ORDER BY c.created_at, c.id`},
	{file: "content/course_sections.jsonl", jsonl: true, query: `
		SELECT to_jsonb(cs)::text FROM course_sections cs JOIN courses c ON c.id = cs.course_id AND c.org_id = $1
		ORDER BY cs.course_id, cs.position, cs.id`},
	{file: "content/course_modules.jsonl", jsonl: true, query: `
		SELECT to_jsonb(cm)::text FROM course_modules cm JOIN courses c ON c.id = cm.course_id AND c.org_id = $1
		WHERE cm.deleted_at IS NULL ORDER BY cm.course_id, cm.position, cm.id`},
	{file: "content/assessments.jsonl", jsonl: true, query: `
		SELECT to_jsonb(s)::text FROM assessments s WHERE s.org_id = $1 ORDER BY s.created_at, s.id`},
	{file: "content/questions.jsonl", jsonl: true, query: `
		SELECT to_jsonb(q)::text FROM questions q WHERE q.org_id = $1 ORDER BY q.id`},
	{file: "content/question_versions.jsonl", jsonl: true, query: `
		SELECT to_jsonb(qv)::text FROM question_versions qv JOIN questions q ON q.id = qv.question_id AND q.org_id = $1
		ORDER BY qv.question_id, qv.version, qv.id`},
}

// Manifest lists what an export holds.
type Manifest struct {
	OrgID       string         `json:"org_id"`
	GeneratedAt time.Time      `json:"generated_at"`
	Files       map[string]int `json:"files"`
	Note        string         `json:"note"`
}

const manifestNote = "Timestamps are UTC. CSV cells that begin with = + - @ are prefixed with an apostrophe. " +
	"Content files are JSON Lines: one record per line. Password hashes and session secrets are never exported."

// Build writes orgID's export as a zip to w, reading every table inside one
// repeatable-read snapshot so the files agree with each other.
func Build(ctx context.Context, db txBeginner, orgID string, w io.Writer) (Manifest, error) {
	tx, err := db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return Manifest{}, fmt.Errorf("orgdata: begin snapshot: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL TIME ZONE 'UTC'`); err != nil {
		return Manifest{}, fmt.Errorf("orgdata: set time zone: %w", err)
	}

	zw := zip.NewWriter(w)
	m := Manifest{OrgID: orgID, GeneratedAt: time.Now().UTC(), Files: map[string]int{}, Note: manifestNote}
	for _, t := range exportTables {
		n, err := writeTable(ctx, tx, zw, t, orgID)
		if err != nil {
			return Manifest{}, err
		}
		m.Files[t.file] = n
	}
	mw, err := zw.Create("manifest.json")
	if err != nil {
		return Manifest{}, fmt.Errorf("orgdata: create manifest: %w", err)
	}
	enc := json.NewEncoder(mw)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return Manifest{}, fmt.Errorf("orgdata: write manifest: %w", err)
	}
	if err := zw.Close(); err != nil {
		return Manifest{}, fmt.Errorf("orgdata: close zip: %w", err)
	}
	return m, nil
}

// writeTable streams one query into the zip and returns its row count.
func writeTable(ctx context.Context, tx pgx.Tx, zw *zip.Writer, t table, orgID string) (int, error) {
	rows, err := tx.Query(ctx, t.query, orgID)
	if err != nil {
		return 0, fmt.Errorf("orgdata: query %s: %w", t.file, err)
	}
	defer rows.Close()
	fw, err := zw.Create(t.file)
	if err != nil {
		return 0, fmt.Errorf("orgdata: create %s: %w", t.file, err)
	}

	var cw *csv.Writer
	if !t.jsonl {
		cw = csv.NewWriter(fw)
		fds := rows.FieldDescriptions()
		header := make([]string, len(fds))
		for i, fd := range fds {
			header[i] = fd.Name
		}
		if err := cw.Write(header); err != nil {
			return 0, fmt.Errorf("orgdata: write %s header: %w", t.file, err)
		}
	}

	n := 0
	cells := make([]*string, len(rows.FieldDescriptions()))
	dest := make([]any, len(cells))
	for i := range cells {
		dest[i] = &cells[i]
	}
	record := make([]string, len(cells))
	for rows.Next() {
		if err := rows.Scan(dest...); err != nil {
			return 0, fmt.Errorf("orgdata: scan %s: %w", t.file, err)
		}
		if t.jsonl {
			if _, err := io.WriteString(fw, *cells[0]+"\n"); err != nil {
				return 0, fmt.Errorf("orgdata: write %s: %w", t.file, err)
			}
		} else {
			for i, c := range cells {
				record[i] = ""
				if c != nil {
					record[i] = httputil.CSVCell(*c)
				}
			}
			if err := cw.Write(record); err != nil {
				return 0, fmt.Errorf("orgdata: write %s: %w", t.file, err)
			}
		}
		n++
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("orgdata: read %s: %w", t.file, err)
	}
	if cw != nil {
		cw.Flush()
		if err := cw.Error(); err != nil {
			return 0, fmt.Errorf("orgdata: flush %s: %w", t.file, err)
		}
	}
	return n, nil
}

// txBeginner is the part of *pgxpool.Pool the builder needs.
type txBeginner interface {
	BeginTx(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error)
}
