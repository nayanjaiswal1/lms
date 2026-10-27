package db_test

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

// devEnrollment is the dev-student enrollment coursegen appends to every fixture; scripts/db-seed-courses.sh
// strips it for deployed databases, which have no such user.
var devEnrollment = regexp.MustCompile(`(?ms)^INSERT INTO enrollments.*?^ON CONFLICT \(user_id, course_id\) DO NOTHING;\n`)

// TestBlankDatabaseTakesPlatformContent is the deploy path on a fresh database: migrations, then the
// production seed (platform author + every generated course fixture, no dev_seed.sql). It fails when a
// fixture needs a row only dev seeding creates, or two sections collide, before a deploy finds out.
func TestBlankDatabaseTakesPlatformContent(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)

	files, err := filepath.Glob("fixtures/*.generated.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("no generated fixtures found: %v", err)
	}
	sort.Strings(files)
	files = append([]string{"fixtures/platform-author.sql"}, files...)

	for _, f := range files {
		sql, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if _, err := pool.Exec(ctx, devEnrollment.ReplaceAllString(string(sql), "")); err != nil {
			t.Fatalf("load %s into a blank database: %v", f, err)
		}
	}

	var courses, recipes int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM courses), (SELECT count(*) FROM lab_recipes WHERE is_platform)`).Scan(&courses, &recipes); err != nil {
		t.Fatal(err)
	}
	if courses == 0 || recipes == 0 {
		t.Fatalf("seeded %d courses and %d platform recipes, want both > 0", courses, recipes)
	}
}
