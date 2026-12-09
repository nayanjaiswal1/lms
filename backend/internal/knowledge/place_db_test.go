package knowledge

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestPlaceMistake_KeepsSubjectAndFollowsMovedPoint(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "place")
	m := Mistake{Subject: "English", Category: "tense", SubTopic: "past"}

	concept, subject, label, err := svc.PlaceMistake(ctx, u, m)
	if err != nil || concept != "English" || subject != "English" {
		t.Fatalf("new point: %q %q %v", concept, subject, err)
	}
	if _, err := svc.Record(ctx, RecordInput{UserID: u, Concept: "Grammar", Cluster: subject, Point: label, Outcome: OutcomeMiss, Source: SourceMistake}); err != nil {
		t.Fatalf("record: %v", err)
	}
	if concept, _, _, err = svc.PlaceMistake(ctx, u, m); err != nil || concept != "Grammar" {
		t.Fatalf("must join the existing point's concept: %q %v", concept, err)
	}
	res, err := svc.Record(ctx, RecordInput{UserID: u, Concept: "Grammar", Cluster: "Other", Point: "articles", Outcome: OutcomeMiss, Source: SourceMistake})
	if err != nil || res.Point.ClusterKey != "English" {
		t.Fatalf("an existing concept keeps its subject: %+v %v", res.Point, err)
	}

	var note string
	if err := pool.QueryRow(ctx, `INSERT INTO learning_annotations (user_id, source_type, annotation_type, text, meta)
		VALUES ($1, 'chat', 'mistake', 'x', '{"topic_tag":"two-sum"}') RETURNING id`, u).Scan(&note); err != nil {
		t.Fatalf("seed mistake: %v", err)
	}
	if _, err := svc.Record(ctx, RecordInput{UserID: u, Concept: "Two Sum", Point: "index", Outcome: OutcomeMiss, Source: SourceMistake, IdemKey: IdemMistake + note}); err != nil {
		t.Fatalf("record tagged: %v", err)
	}
	if concept, _, _, err = svc.PlaceMistake(ctx, u, Mistake{TopicTag: "two-sum", Category: "bounds"}); err != nil || concept != "Two Sum" {
		t.Fatalf("a tag must follow its earlier mistakes: %q %v", concept, err)
	}
}
