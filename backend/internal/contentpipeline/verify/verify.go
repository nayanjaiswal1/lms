package verify

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/labs"
)

var DefaultSeeds = []string{"seed-1", "seed-2", "seed-3"}

const (
	frozenTime = "2024-01-01 00:00:00"

	stepTimeoutSec = 300
)

type Options struct {
	Seeds []string

	Images map[string]Image

	LabCache *DirCache

	CheckerID string

	Tenant bool

	OnLab func(LabResult)
}

type SkipKind string

const (
	SkipRecipe   SkipKind = "recipe"
	SkipCode     SkipKind = "code"
	SkipNoGrader SkipKind = "no_grader"
)

type LabResult struct {
	Key      string   `json:"key"`
	Type     string   `json:"type"`
	Skipped  string   `json:"skipped,omitempty"`
	SkipKind SkipKind `json:"skip_kind,omitempty"`

	Exempt   bool     `json:"exempt,omitempty"`
	Failures []string `json:"failures,omitempty"`

	CacheHit bool          `json:"-"`
	Reason   string        `json:"-"`
	Duration time.Duration `json:"-"`
}

type Result struct {
	Digest string `json:"digest"`

	Images    map[string]string `json:"images,omitempty"`
	CheckerID string            `json:"checker_id,omitempty"`

	Tenant bool        `json:"tenant,omitempty"`
	Labs   []LabResult `json:"labs"`
}

func (r *Result) Passed() bool {
	for _, l := range r.Labs {
		if len(l.Failures) > 0 || (r.Tenant && l.Skipped != "" && !l.Exempt) {
			return false
		}
	}
	return true
}

func (r *Result) Skipped() []string {
	out := []string{}
	for _, l := range r.Labs {
		if l.Skipped != "" {
			out = append(out, l.Key)
		}
	}
	return out
}

func Load(path string) (release.Bundle, bundle.Tree, error) {
	st, err := os.Stat(path)
	if err != nil {
		return release.Bundle{}, nil, fmt.Errorf("verify.Load: %w", err)
	}
	var t bundle.Tree
	if st.IsDir() {
		t, err = bundle.ReadDir(path)
	} else {
		var raw []byte
		if raw, err = os.ReadFile(path); err == nil {
			t, err = release.ReadArchive(raw)
		}
	}
	if err != nil {
		return release.Bundle{}, nil, fmt.Errorf("verify.Load: %w", err)
	}
	b, err := release.Build(t)
	if err != nil {
		return release.Bundle{}, nil, fmt.Errorf("verify.Load: %w", err)
	}
	return b, t, nil
}

func VerifyBundle(ctx context.Context, rt labs.ContainerRuntime, b release.Bundle, t bundle.Tree, opts Options) (*Result, error) {
	iso, ok := rt.(labs.IsolatedStarter)
	if !ok {
		return nil, errors.New("verify.VerifyBundle: the runtime cannot start network-less sandboxes")
	}
	if opts.LabCache != nil && (opts.Images == nil || opts.CheckerID == "") {
		return nil, errors.New("verify.VerifyBundle: a lab cache needs the resolved images and a checker id")
	}
	if len(opts.Seeds) == 0 {
		opts.Seeds = DefaultSeeds
	}
	course, err := bundle.ToCanonical(t)
	if err != nil {
		return nil, fmt.Errorf("verify.VerifyBundle: %w", err)
	}
	specs := LabSpecs(course)

	res := &Result{Digest: b.Digest, CheckerID: opts.CheckerID, Tenant: opts.Tenant, Labs: []LabResult{}}
	for _, ml := range b.Manifest.Labs {
		spec := specs[ml.StableKey]
		if spec == nil {
			return nil, fmt.Errorf("verify.VerifyBundle: manifest lab %s is not in the bundle", ml.StableKey)
		}
		lr := LabResult{Key: ml.StableKey, Type: spec.LabType}
		switch {
		case spec.RecipeSpec != nil && opts.Tenant:
			lr.Failures = []string{"recipe labs are platform content and cannot be released by a tenant"}
		case spec.RecipeSpec != nil:
			lr.SkipKind, lr.Skipped = SkipRecipe, "recipe lab: verified against the block tree by coursegen blocks verify"
		case spec.LabType == "code":
			lr.SkipKind, lr.Skipped = SkipCode, "code lab: graded by the code executor, not a container"
			lr.Exempt = opts.Tenant
		case !hasGradableTask(spec) && opts.Tenant:
			lr.Failures = []string{"no task has a verification_script, so nothing can be graded"}
		case !hasGradableTask(spec):
			lr.SkipKind, lr.Skipped = SkipNoGrader, "no task has a verification_script"
		default:
			if err := runContainerLab(ctx, rt, iso, spec, opts, res, &lr); err != nil {
				return nil, fmt.Errorf("verify.VerifyBundle: lab %s: %w", ml.StableKey, err)
			}
		}
		res.Labs = append(res.Labs, lr)
		if opts.OnLab != nil {
			opts.OnLab(lr)
		}
	}
	return res, nil
}

func runContainerLab(ctx context.Context, rt labs.ContainerRuntime, iso labs.IsolatedStarter, spec *canonical.LabSpec, opts Options, res *Result, lr *LabResult) error {
	ref := spec.Environment
	var img Image
	if opts.Images != nil {
		var ok bool
		if img, ok = opts.Images[spec.Environment]; !ok {
			return fmt.Errorf("environment %q has no resolved image", spec.Environment)
		}
		ref = img.ID
		if res.Images == nil {
			res.Images = map[string]string{}
		}
		res.Images[spec.Environment] = img.ID
	}
	labKey := ""
	if opts.LabCache != nil && !opts.Tenant {
		var err error
		if labKey, err = LabKey(spec, opts.Seeds, img, opts.CheckerID); err != nil {
			return err
		}
		_, hit, err := opts.LabCache.Get(labKey)
		if err != nil {
			return fmt.Errorf("lab cache get: %w", err)
		}
		if hit {
			lr.CacheHit = true
			return nil
		}
		lr.Reason = opts.LabCache.missReason(labKey)
	}
	start := time.Now()
	fails, err := verifyContainerLab(ctx, rt, iso, spec, ref, opts.Seeds)
	lr.Duration = time.Since(start)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		fails = append(fails, fmt.Sprintf("sandbox could not run: %v", err))
	}
	lr.Failures = fails
	if labKey != "" && len(fails) == 0 {
		if err := opts.LabCache.Put(labKey, &Result{Labs: []LabResult{*lr}}); err != nil {
			return fmt.Errorf("lab cache put: %w", err)
		}
	}
	return nil
}

const (
	convergeRetries = 20
	convergeDelay   = 2 * time.Second
	setupRetries    = 20
	setupRetryDelay = 2 * time.Second
)

func LabSpecs(c bundle.Course) map[string]*canonical.LabSpec {
	out := map[string]*canonical.LabSpec{}
	for _, d := range c.Docs {
		switch d.Kind {
		case canonical.KindLesson:
			if d.Lesson.Lab != nil {
				out[d.Lesson.IDKey] = d.Lesson.Lab
			}
		case canonical.KindLab:
			out[d.Lab.IDKey] = &d.Lab.LabSpec
		}
	}
	return out
}

func hasGradableTask(l *canonical.LabSpec) bool {
	for _, tk := range l.Tasks {
		if strings.TrimSpace(tk.VerificationScript) != "" {
			return true
		}
	}
	return false
}

func verifyContainerLab(ctx context.Context, rt labs.ContainerRuntime, iso labs.IsolatedStarter, l *canonical.LabSpec, image string, seeds []string) ([]string, error) {
	if strings.TrimSpace(l.Environment) == "" {
		return []string{"lab has no environment image"}, nil
	}
	starter, err := starterTar(l.Files)
	if err != nil {
		return nil, err
	}
	for _, seed := range seeds {
		var fails []string
		for _, phase := range []struct {
			name string
			run  func(*sandbox) ([]string, error)
		}{
			{"untouched", func(s *sandbox) ([]string, error) { return s.mustFail(l, "on the untouched starter") }},
			{"solve", func(s *sandbox) ([]string, error) { return s.solve(l) }},
			{"cheat", func(s *sandbox) ([]string, error) { return s.mustFail(l, "on an empty sandbox (cheatable)") }},
		} {
			f, err := withSandbox(ctx, rt, iso, l, image, starter, seed, phase.name, phase.run)
			if err != nil {
				return nil, err
			}
			for _, m := range f {
				fails = append(fails, fmt.Sprintf("[%s %s] %s", seed, phase.name, m))
			}
		}
		if len(fails) > 0 {
			return fails, nil
		}
	}
	return nil, nil
}

func starterTar(files []canonical.LabFile) ([]byte, error) {
	if len(files) == 0 {
		return nil, nil
	}
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	sorted := append([]canonical.LabFile(nil), files...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })
	for _, f := range sorted {
		if err := tw.WriteHeader(&tar.Header{Name: f.Path, Mode: 0o644, Size: int64(len(f.Content)), Typeflag: tar.TypeReg}); err != nil {
			return nil, fmt.Errorf("starter file %s: %w", f.Path, err)
		}
		if _, err := tw.Write([]byte(f.Content)); err != nil {
			return nil, fmt.Errorf("starter file %s: %w", f.Path, err)
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type sandbox struct {
	ctx  context.Context
	rt   labs.ContainerRuntime
	id   string
	seed string
}

func withSandbox(ctx context.Context, rt labs.ContainerRuntime, iso labs.IsolatedStarter, l *canonical.LabSpec, image string, starter []byte, seed, phase string, fn func(*sandbox) ([]string, error)) ([]string, error) {
	var rnd [6]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return nil, fmt.Errorf("sandbox id: %w", err)
	}
	id, _, err := iso.StartIsolatedValidation(ctx, "content-"+phase+"-"+hex.EncodeToString(rnd[:]), image)
	if err != nil {
		return nil, fmt.Errorf("start sandbox: %w", err)
	}
	defer func() { _ = rt.Kill(context.Background(), id) }()
	if _, err := labs.WaitContainerReady(ctx, rt, id); err != nil {
		return nil, fmt.Errorf("sandbox not ready: %w", err)
	}
	s := &sandbox{ctx: ctx, rt: rt, id: id, seed: seed}
	if phase != "cheat" {
		if len(starter) > 0 {
			if err := labs.ExtractWorkspace(ctx, rt, id, starter); err != nil {
				return nil, err
			}
		}
		if strings.TrimSpace(l.SetupScript) != "" {
			var stderr string
			var code int
			for attempt := 0; ; attempt++ {
				var err error
				_, stderr, code, err = rt.ExecSetup(ctx, id, l.SetupScript, labs.SetupScriptTimeoutSeconds)
				if err != nil {
					return nil, fmt.Errorf("setup_script: %w", err)
				}
				if code == 0 || attempt >= setupRetries {
					break
				}
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(setupRetryDelay):
				}
			}
			if code != 0 {
				return []string{fmt.Sprintf("setup_script exited %d: %s", code, strings.TrimSpace(stderr))}, nil
			}
		}
	}
	return fn(s)
}

func (s *sandbox) run(script string) (int, string, error) {
	wrapped := fmt.Sprintf("export MF_VERIFY_SEED=%s TZ=UTC; if command -v faketime >/dev/null 2>&1; then exec faketime %s bash -c %s; fi\n%s",
		labs.ShellQuote(s.seed), labs.ShellQuote(frozenTime), labs.ShellQuote(script), script)
	stdout, stderr, code, err := s.rt.Exec(s.ctx, s.id, wrapped, stepTimeoutSec)
	if err != nil {
		return 0, "", err
	}
	return code, strings.TrimSpace(stderr + stdout), nil
}

func (s *sandbox) mustFail(l *canonical.LabSpec, what string) ([]string, error) {
	var fails []string
	for _, tk := range l.Tasks {
		if strings.TrimSpace(tk.VerificationScript) == "" {
			continue
		}
		code, _, err := s.run(tk.VerificationScript)
		if err != nil {
			return nil, err
		}
		if code == 0 {
			fails = append(fails, fmt.Sprintf("task %s: verification passes %s", tk.IDKey, what))
		}
	}
	return fails, nil
}

func (s *sandbox) solve(l *canonical.LabSpec) ([]string, error) {
	var fails []string
	for _, tk := range l.Tasks {
		if strings.TrimSpace(tk.VerificationScript) == "" {
			continue
		}
		if strings.TrimSpace(tk.SolutionScript) == "" {
			fails = append(fails, fmt.Sprintf("task %s: no solution_script, so it cannot be proven solvable", tk.IDKey))
			continue
		}

		code, out, err := s.run("cd " + labs.WorkspaceDir + " 2>/dev/null\n" + tk.SolutionScript)
		if err != nil {
			return nil, err
		}
		if code != 0 {
			fails = append(fails, fmt.Sprintf("task %s: solution_script exited %d: %s", tk.IDKey, code, out))
			continue
		}

		for attempt := 0; ; attempt++ {
			code, out, err = s.run(tk.VerificationScript)
			if err != nil {
				return nil, err
			}
			if code == 0 {
				break
			}
			if attempt >= convergeRetries {
				fails = append(fails, fmt.Sprintf("task %s: verification fails after the solution: %s", tk.IDKey, out))
				break
			}
			select {
			case <-s.ctx.Done():
				return nil, s.ctx.Err()
			case <-time.After(convergeDelay):
			}
		}
	}
	return fails, nil
}
