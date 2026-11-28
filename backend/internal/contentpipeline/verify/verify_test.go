package verify

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/labs"
)

// fakeRT is a scripted sandbox runtime: no Docker. A sandbox is "prepared"
// when it got the lab's setup/starter files, and "solved" once a
// SOLUTION_MARK script ran in it. A VERIFY_MARK script passes when solved, or
// (per flag) in an untouched prepared sandbox or in an empty one.
type fakeRT struct {
	labs.ContainerRuntime // nil: any call outside the ones below panics
	untouchedPasses       bool
	cheatPasses           bool

	solutions []string // the exact solution scripts run

	mu     sync.Mutex
	next   int
	box    map[string]*fakeBox
	starts int
	images []string // the image reference each sandbox was started from
}

type fakeBox struct{ prepared, solved bool }

func (f *fakeRT) StartIsolatedValidation(_ context.Context, _, image string) (string, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.images = append(f.images, image)
	if f.box == nil {
		f.box = map[string]*fakeBox{}
	}
	f.next++
	f.starts++
	id := fmt.Sprintf("box-%d", f.next)
	f.box[id] = &fakeBox{}
	return id, "", nil
}
func (f *fakeRT) Kill(context.Context, string) error { return nil }
func (f *fakeRT) ExecSetup(_ context.Context, id, _ string, _ int) (string, string, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.box[id].prepared = true
	return "", "", 0, nil
}
func (f *fakeRT) ExecStdin(_ context.Context, id, _ string, _ []byte, _ int) (string, string, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.box[id].prepared = true
	return "", "", 0, nil
}
func (f *fakeRT) Exec(_ context.Context, id, script string, _ int) (string, string, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b := f.box[id]
	switch {
	case strings.Contains(script, "lab-ready"):
		return "", "", 0, nil
	case strings.Contains(script, "SOLUTION_MARK"):
		f.solutions = append(f.solutions, script)
		b.solved = true
		return "", "", 0, nil
	case strings.Contains(script, "VERIFY_MARK"):
		ok := b.solved || (b.prepared && f.untouchedPasses) || (!b.prepared && f.cheatPasses)
		if ok {
			return "", "", 0, nil
		}
		return "", "not done", 1, nil
	}
	return "", "unexpected script", 2, nil
}

func labBundle(t *testing.T) (release.Bundle, bundle.Tree) {
	t.Helper()
	meta := canonical.CourseMeta{Slug: "c", Title: "C", Description: "d", Difficulty: "beginner"}
	lab := &canonical.Lab{
		Common: canonical.Common{Kind: canonical.KindLab, IDKey: "l", Course: "c", Section: "s", SectionTitle: "S", Title: "L"},
		LabSpec: canonical.LabSpec{
			LabType: "terminal", Environment: "img:1", SetupScript: "echo setup",
			Files: []canonical.LabFile{{Path: "a.txt", Content: "start"}},
			Tasks: []canonical.Task{{IDKey: "t1", Title: "T", Description: "do it", Points: 10, VerificationScript: "VERIFY_MARK", SolutionScript: "SOLUTION_MARK"}},
		},
	}
	tr, err := bundle.FromCanonical(bundle.Course{Meta: meta, Docs: []*canonical.Document{{Kind: canonical.KindLab, Lab: lab}}})
	if err != nil {
		t.Fatal(err)
	}
	b, err := release.Build(tr)
	if err != nil {
		t.Fatal(err)
	}
	return b, tr
}

func TestVerifyBundle(t *testing.T) {
	b, tr := labBundle(t)
	cases := []struct {
		name string
		rt   *fakeRT
		want string // substring of the failure, "" = pass
	}{
		{"good lab passes", &fakeRT{}, ""},
		{"untouched state already passes", &fakeRT{untouchedPasses: true}, "untouched starter"},
		{"cheat (empty sandbox) passes", &fakeRT{cheatPasses: true}, "empty sandbox"},
	}
	for _, tc := range cases {
		res, err := VerifyBundle(context.Background(), tc.rt, b, tr, Options{})
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if tc.want == "" {
			if !res.Passed() || len(res.Labs) != 1 {
				t.Errorf("%s: %+v", tc.name, res)
			}
			// 3 seeds x (untouched, solve, cheat)
			if tc.rt.starts != 9 {
				t.Errorf("%s: %d sandboxes, want 9", tc.name, tc.rt.starts)
			}
			continue
		}
		if res.Passed() || !strings.Contains(strings.Join(res.Labs[0].Failures, "\n"), tc.want) {
			t.Errorf("%s: failures = %v, want %q", tc.name, res.Labs[0].Failures, tc.want)
		}
	}
}

// A passed lab is cached on disk under its own image and the checker id: rebuilding another image keeps the hit,
// while rebuilding its own image or changing the verifier runs it again. Sandboxes start from the resolved id.
func TestVerifyBundleLabCacheKey(t *testing.T) {
	b, tr := labBundle(t)
	cache := &DirCache{Dir: t.TempDir()}
	images := func(own, other string) map[string]Image {
		return map[string]Image{"img:1": {ID: own, Class: classRunc}, "other:1": {ID: other, Class: classRunc}}
	}
	run := func(own, other, checker string) (LabResult, *fakeRT) {
		t.Helper()
		rt := &fakeRT{}
		res, err := VerifyBundle(context.Background(), rt, b, tr, Options{Images: images(own, other), LabCache: cache, CheckerID: checker})
		if err != nil || !res.Passed() {
			t.Fatalf("verify: %+v %v", res, err)
		}
		if res.Images["img:1"] != own || len(res.Images) != 1 {
			t.Fatalf("result images = %v, want only img:1 -> %s", res.Images, own)
		}
		return res.Labs[0], rt
	}
	first, rt := run("sha256:a1", "sha256:b1", "checker1")
	if first.CacheHit || rt.starts == 0 {
		t.Fatalf("first run must run the lab: %+v", first)
	}
	for _, image := range rt.images {
		if image != "sha256:a1" {
			t.Fatalf("sandbox started from %q, want the resolved id", image)
		}
	}
	if l, rt := run("sha256:a1", "sha256:b2", "checker1"); !l.CacheHit || rt.starts != 0 {
		t.Fatalf("an unrelated image change must keep the hit: %+v", l)
	}
	if l, rt := run("sha256:a2", "sha256:b1", "checker1"); l.CacheHit || rt.starts == 0 || l.Reason != "changed: image" {
		t.Fatalf("a new lab image must run the lab: %+v", l)
	}
	if l, rt := run("sha256:a1", "sha256:b1", "checker2"); l.CacheHit || rt.starts == 0 || l.Reason != "changed: checker" {
		t.Fatalf("a new checker id must run the lab: %+v", l)
	}
}

// A runtime that cannot cut the network must be refused, never run with it on.
func TestVerifyBundleRequiresIsolation(t *testing.T) {
	b, tr := labBundle(t)
	_, err := VerifyBundle(context.Background(), struct{ labs.ContainerRuntime }{}, b, tr, Options{})
	if err == nil || !strings.Contains(err.Error(), "network") {
		t.Fatalf("err = %v", err)
	}
}

func specBundle(t *testing.T, spec canonical.LabSpec) (release.Bundle, bundle.Tree) {
	t.Helper()
	meta := canonical.CourseMeta{Slug: "c", Title: "C", Description: "d", Difficulty: "beginner"}
	lab := &canonical.Lab{
		Common:  canonical.Common{Kind: canonical.KindLab, IDKey: "l", Course: "c", Section: "s", SectionTitle: "S", Title: "L"},
		LabSpec: spec,
	}
	tr, err := bundle.FromCanonical(bundle.Course{Meta: meta, Docs: []*canonical.Document{{Kind: canonical.KindLab, Lab: lab}}})
	if err != nil {
		t.Fatal(err)
	}
	b, err := release.Build(tr)
	if err != nil {
		t.Fatal(err)
	}
	return b, tr
}

// Invariant 5: a tenant lab with nothing to grade fails; first-party skips it.
func TestVerifyBundleTenantUngradableLabFails(t *testing.T) {
	b, tr := specBundle(t, canonical.LabSpec{LabType: "playground", Environment: "img:1"})
	for _, tenant := range []bool{false, true} {
		res, err := VerifyBundle(context.Background(), &fakeRT{}, b, tr, Options{Tenant: tenant})
		if err != nil {
			t.Fatal(err)
		}
		if tenant && (res.Passed() || len(res.Labs[0].Failures) == 0 || res.Labs[0].Skipped != "") {
			t.Errorf("tenant: ungradable lab must fail, got %+v", res.Labs[0])
		}
		if !tenant && (!res.Passed() || len(res.Skipped()) != 1) {
			t.Errorf("first-party: ungradable lab stays a skip, got %+v", res.Labs[0])
		}
	}
}

// A code lab is the only permitted tenant skip, and it is exempt.
func TestVerifyBundleTenantCodeLabSkipIsExempt(t *testing.T) {
	b, tr := specBundle(t, canonical.LabSpec{LabType: "code", Environment: "img:1",
		Tasks: []canonical.Task{{IDKey: "t1", Title: "T", Description: "d", Points: 1, VerificationScript: "x"}}})
	res, err := VerifyBundle(context.Background(), &fakeRT{}, b, tr, Options{Tenant: true})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Passed() || !res.Labs[0].Exempt || res.Labs[0].Skipped == "" {
		t.Errorf("code lab should be an exempt skip, got %+v", res.Labs[0])
	}
}

func TestResultPassedTenantRejectsNonExemptSkip(t *testing.T) {
	skipped := LabResult{Key: "l", Skipped: "why"}
	if (&Result{Tenant: true, Labs: []LabResult{skipped}}).Passed() {
		t.Error("tenant result with a non-exempt skip must not pass")
	}
	if !(&Result{Labs: []LabResult{skipped}}).Passed() {
		t.Error("first-party skip must not fail the result")
	}
}

// Tenant content is untrusted and verified under other rules: it never reads or writes the shared lab cache.
func TestVerifyBundleTenantIgnoresLabCache(t *testing.T) {
	b, tr := labBundle(t)
	opts := Options{Images: map[string]Image{"img:1": {ID: "sha256:a1", Class: classRunc}}, LabCache: &DirCache{Dir: t.TempDir()}, CheckerID: "c"}
	if _, err := VerifyBundle(context.Background(), &fakeRT{}, b, tr, opts); err != nil {
		t.Fatal(err)
	}
	opts.Tenant = true
	rt := &fakeRT{}
	if res, err := VerifyBundle(context.Background(), rt, b, tr, opts); err != nil || !res.Tenant || rt.starts == 0 {
		t.Errorf("tenant run must not reuse a first-party pass: %+v %v", res, err)
	}
}

// A student types the solution in a terminal that opens in the workspace, so relative paths in solutions only
// resolve when the verifier runs them from there.
func TestVerifyBundleRunsSolutionsFromTheWorkspace(t *testing.T) {
	b, tr := labBundle(t)
	rt := &fakeRT{}
	if _, err := VerifyBundle(context.Background(), rt, b, tr, Options{}); err != nil {
		t.Fatal(err)
	}
	if len(rt.solutions) == 0 || !strings.Contains(rt.solutions[0], "cd "+labs.WorkspaceDir) {
		t.Fatalf("solution did not start in the workspace: %v", rt.solutions)
	}
}
