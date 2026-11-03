package wiki

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/pagination"
)

var (
	ErrForbidden       = errors.New("wiki: forbidden")
	ErrValidation      = errors.New("wiki: validation failed")
	ErrCourseNotFound  = errors.New("wiki: course not found")
	ErrTemplateInvalid = errors.New("wiki: template not accessible")
)

// emptyDoc is a minimal valid TipTap/ProseMirror document — used as a new
// page's starting content when no template is supplied. An actually-empty
// `{}` is not a document TipTap can load.
var emptyDoc = json.RawMessage(`{"type":"doc","content":[{"type":"paragraph"}]}`)

type Service struct {
	repo        *Repo
	coursesRepo *courses.Repo
}

func NewService(repo *Repo, coursesRepo *courses.Repo) *Service {
	return &Service{repo: repo, coursesRepo: coursesRepo}
}

// Permission codes behind Access.
const (
	PermManageSpaces    = "wiki.manage_spaces"
	PermCreateSpaces    = "wiki.create_spaces"
	PermModerate        = "content.moderate"
	PermOverseeProjects = "projects.oversee"
)

// Access is the caller's wiki-relevant permission set in the org, resolved
// once per request (ResolveAccess) and passed to every Service method.
type Access struct {
	// Manage (wiki.manage_spaces): read every course-linked space, see
	// drafts, create pages in org/course spaces and templates, edit own pages.
	Manage bool
	// CreateSpaces (wiki.create_spaces): create org/course spaces.
	CreateSpaces bool
	// Moderate (content.moderate): edit/delete any space, page, comment or
	// template in the org.
	Moderate bool
	// OverseeProjects (projects.oversee): full access to every project-scoped
	// space regardless of project membership (02 §7.0).
	OverseeProjects bool
}

// ResolveAccess reads the caller's effective permissions in orgID once and
// maps them onto Access.
func ResolveAccess(ctx context.Context, perms *authz.Service, userID, orgID string) (Access, error) {
	codes, err := perms.GetEffectivePermissions(ctx, userID, orgID)
	if err != nil {
		return Access{}, fmt.Errorf("wiki: resolve access: %w", err)
	}
	return Access{
		Manage:          slices.Contains(codes, PermManageSpaces),
		CreateSpaces:    slices.Contains(codes, PermCreateSpaces),
		Moderate:        slices.Contains(codes, PermModerate),
		OverseeProjects: slices.Contains(codes, PermOverseeProjects),
	}, nil
}

// projectRoleRank mirrors workspace.RoleAtLeast's own ranking without
// importing that package (workspace imports wiki for CreateProjectSpaceTx,
// so the reverse import would cycle). Keep in sync with workspace/models.go.
var projectRoleRank = map[string]int{"viewer": 1, "member": 2, "manager": 3, "owner": 4}

func projectRoleAtLeast(role, min string) bool {
	return projectRoleRank[role] >= projectRoleRank[min] && projectRoleRank[role] > 0
}

// canAccessProjectSpace reports whether the caller may act on a project-
// scoped wiki space's project at least at project role min ("viewer" for
// read, "member" for edit, "manager" for delete) — a projects.oversee holder
// always may (02 §7.0).
func (s *Service) canAccessProjectSpace(ctx context.Context, acc Access, userID, projectID, min string) (bool, error) {
	if acc.OverseeProjects {
		return true, nil
	}
	role, err := s.repo.getProjectMemberRole(ctx, projectID, userID)
	if err != nil {
		return false, err
	}
	return projectRoleAtLeast(role, min), nil
}

// canEditPage mirrors docs/wiki.md's permission table for an org-wide/
// course-linked page: content.moderate edits any page, wiki.manage_spaces
// only pages the caller created, everyone else never. Project-scoped pages go through
// canAccessProjectSpace instead (role >= member to edit, >= manager to
// delete) — see UpdatePage/MovePage/DeletePage below.
func canEditPage(acc Access, userID string, p Page) bool {
	if acc.Moderate {
		return true
	}
	return acc.Manage && p.CreatedBy == userID
}

// ─── Spaces ───────────────────────────────────────────────────────────────────

// ListSpaces hides course-linked spaces from students not enrolled in that
// course, and project-scoped spaces from anyone not an active member of that
// project (02 §7.0) — org-wide spaces (CourseID and ProjectID nil) are
// visible to every org member. Every space goes through canReadSpace rather
// than a manager-wide shortcut, since a project space's visibility depends on
// project membership, not the org-level manager roles that shortcut checked.
func (s *Service) ListSpaces(ctx context.Context, orgID, userID string, acc Access) ([]Space, error) {
	all, err := s.repo.ListSpaces(ctx, orgID)
	if err != nil {
		return nil, err
	}
	out := make([]Space, 0, len(all))
	for _, sp := range all {
		visible, err := s.canReadSpace(ctx, acc, userID, sp)
		if err != nil {
			return nil, err
		}
		if visible {
			out = append(out, sp)
		}
	}
	return out, nil
}

func (s *Service) canReadSpace(ctx context.Context, acc Access, userID string, sp Space) (bool, error) {
	if sp.ProjectID != nil {
		return s.canAccessProjectSpace(ctx, acc, userID, *sp.ProjectID, "viewer")
	}
	if sp.CourseID == nil || acc.Manage {
		return true, nil
	}
	enrolled, err := s.coursesRepo.IsEnrolled(ctx, userID, *sp.CourseID)
	if err != nil {
		return false, fmt.Errorf("wiki: check enrollment: %w", err)
	}
	return enrolled, nil
}

func (s *Service) CreateSpace(ctx context.Context, orgID, userID string, acc Access, req CreateSpaceRequest) (Space, error) {
	if !acc.CreateSpaces {
		return Space{}, ErrForbidden
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return Space{}, ErrValidation
	}
	visibility := req.Visibility
	if visibility == "" {
		visibility = "members"
	}
	if req.CourseID != nil {
		if _, err := s.coursesRepo.GetCourse(ctx, orgID, *req.CourseID); err != nil {
			if errors.Is(err, courses.ErrNotFound) {
				return Space{}, ErrCourseNotFound
			}
			return Space{}, fmt.Errorf("wiki: load course: %w", err)
		}
	}
	slug := courses.Slugify(name)
	return s.repo.CreateSpace(ctx, orgID, name, slug, req.Description, req.Icon, req.CourseID, visibility, userID)
}

func (s *Service) GetSpace(ctx context.Context, orgID, userID string, acc Access, slug string) (SpaceWithTree, error) {
	sp, err := s.repo.GetSpaceBySlug(ctx, orgID, slug)
	if err != nil {
		return SpaceWithTree{}, err
	}
	visible, err := s.canReadSpace(ctx, acc, userID, sp)
	if err != nil {
		return SpaceWithTree{}, err
	}
	if !visible {
		return SpaceWithTree{}, ErrForbidden
	}
	tree, err := s.repo.GetPageTree(ctx, sp.ID)
	if err != nil {
		return SpaceWithTree{}, err
	}
	if !acc.Manage {
		tree = filterPublished(tree)
	}
	return SpaceWithTree{Space: sp, Tree: tree}, nil
}

// filterPublished drops draft pages from a tree shown to students — instructors
// and above see drafts so they can finish writing them.
func filterPublished(nodes []PageTreeNode) []PageTreeNode {
	out := []PageTreeNode{}
	for _, n := range nodes {
		n.Children = filterPublished(n.Children)
		if n.Status == "published" || len(n.Children) > 0 {
			out = append(out, n)
		}
	}
	return out
}

// GetPageTree returns just the tree for a space already resolved to an ID
// (the sidebar re-fetches this after a page create/move without re-fetching
// the whole space+tree payload GetSpace returns).
func (s *Service) GetPageTree(ctx context.Context, orgID, userID string, acc Access, spaceID string) ([]PageTreeNode, error) {
	sp, err := s.repo.GetSpaceByID(ctx, orgID, spaceID)
	if err != nil {
		return nil, err
	}
	visible, err := s.canReadSpace(ctx, acc, userID, sp)
	if err != nil {
		return nil, err
	}
	if !visible {
		return nil, ErrForbidden
	}
	tree, err := s.repo.GetPageTree(ctx, sp.ID)
	if err != nil {
		return nil, err
	}
	if !acc.Manage {
		tree = filterPublished(tree)
	}
	return tree, nil
}

func (s *Service) UpdateSpace(ctx context.Context, orgID, userID string, acc Access, id string, req UpdateSpaceRequest) (Space, error) {
	sp, err := s.repo.GetSpaceByID(ctx, orgID, id)
	if err != nil {
		return Space{}, err
	}
	if !acc.Moderate && sp.CreatedBy != userID {
		return Space{}, ErrForbidden
	}
	return s.repo.UpdateSpace(ctx, orgID, id, req)
}

// DeleteSpace is additionally gated at the route layer on content.moderate —
// this check is defense in depth.
func (s *Service) DeleteSpace(ctx context.Context, orgID string, acc Access, id string) error {
	if !acc.Moderate {
		return ErrForbidden
	}
	return s.repo.DeleteSpace(ctx, orgID, id)
}

// ─── Pages ────────────────────────────────────────────────────────────────────

func (s *Service) CreatePage(ctx context.Context, orgID, userID string, acc Access, spaceID string, req CreatePageRequest) (Page, error) {
	sp, err := s.repo.GetSpaceByID(ctx, orgID, spaceID)
	if err != nil {
		return Page{}, err
	}
	if sp.ProjectID != nil {
		allowed, err := s.canAccessProjectSpace(ctx, acc, userID, *sp.ProjectID, "member")
		if err != nil {
			return Page{}, err
		}
		if !allowed {
			return Page{}, ErrForbidden
		}
	} else if !acc.Manage {
		return Page{}, ErrForbidden
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return Page{}, ErrValidation
	}

	content := emptyDoc
	if req.TemplateID != nil {
		tpl, err := s.repo.GetTemplate(ctx, orgID, *req.TemplateID)
		if err != nil {
			return Page{}, err
		}
		if tpl.OrgID != nil && *tpl.OrgID != orgID {
			return Page{}, ErrTemplateInvalid
		}
		content = tpl.Content
	}

	if req.ParentID != nil {
		if _, err := s.parentInSpace(ctx, orgID, spaceID, *req.ParentID); err != nil {
			return Page{}, err
		}
	}

	slug := courses.Slugify(title)
	searchText := extractText(content)
	return s.repo.CreatePage(ctx, spaceID, title, slug, req.ParentID, req.Emoji, content, searchText, userID)
}

func (s *Service) GetPage(ctx context.Context, orgID, userID string, acc Access, id string) (PageDetail, error) {
	p, err := s.repo.GetPage(ctx, orgID, id)
	if err != nil {
		return PageDetail{}, err
	}
	sp, err := s.repo.GetSpaceByID(ctx, orgID, p.SpaceID)
	if err != nil {
		return PageDetail{}, err
	}
	visible, err := s.canReadSpace(ctx, acc, userID, sp)
	if err != nil {
		return PageDetail{}, err
	}
	if !visible {
		return PageDetail{}, ErrForbidden
	}
	if p.Status != "published" {
		canSeeDraft := acc.Manage
		if !canSeeDraft && sp.ProjectID != nil {
			canSeeDraft, err = s.canAccessProjectSpace(ctx, acc, userID, *sp.ProjectID, "member")
			if err != nil {
				return PageDetail{}, err
			}
		}
		if !canSeeDraft {
			return PageDetail{}, ErrForbidden
		}
	}
	breadcrumb, err := s.repo.GetBreadcrumb(ctx, id)
	if err != nil {
		return PageDetail{}, err
	}
	comments, err := s.repo.ListComments(ctx, id)
	if err != nil {
		return PageDetail{}, err
	}
	return PageDetail{Page: p, SpaceSlug: sp.Slug, SpaceName: sp.Name, Breadcrumb: breadcrumb, Comments: comments}, nil
}

// canEditOrDeletePage resolves the page's space and checks the right ACL for
// it: project-scoped spaces use canAccessProjectSpace at min ("member" to
// edit, "manager" to delete); everything else keeps canEditPage's existing
// admin/creator rule.
func (s *Service) canEditOrDeletePage(ctx context.Context, orgID, userID string, acc Access, p Page, min string) (bool, error) {
	sp, err := s.repo.GetSpaceByID(ctx, orgID, p.SpaceID)
	if err != nil {
		return false, err
	}
	if sp.ProjectID != nil {
		return s.canAccessProjectSpace(ctx, acc, userID, *sp.ProjectID, min)
	}
	return canEditPage(acc, userID, p), nil
}

func (s *Service) UpdatePage(ctx context.Context, orgID, userID string, acc Access, id string, req UpdatePageRequest) (Page, error) {
	existing, err := s.repo.GetPage(ctx, orgID, id)
	if err != nil {
		return Page{}, err
	}
	allowed, err := s.canEditOrDeletePage(ctx, orgID, userID, acc, existing, "member")
	if err != nil {
		return Page{}, err
	}
	if !allowed {
		return Page{}, ErrForbidden
	}
	if req.Title != nil && strings.TrimSpace(*req.Title) == "" {
		return Page{}, ErrValidation
	}
	if req.ParentID != nil {
		if req.ClearParent {
			return Page{}, ErrValidation
		}
		if err := s.checkNewParent(ctx, orgID, existing, *req.ParentID); err != nil {
			return Page{}, err
		}
	}

	var searchText *string
	if req.Content != nil {
		t := extractText(*req.Content)
		searchText = &t
	}
	return s.repo.UpdatePage(ctx, orgID, id, req.Title, req.Content, searchText, req.Status, req.Emoji,
		req.ParentID != nil || req.ClearParent, req.ParentID, req.OrderIndex, req.OKFMetadata, userID)
}

// parentInSpace loads parentID, rejecting one outside spaceID (another space
// or another org) as a validation error.
func (s *Service) parentInSpace(ctx context.Context, orgID, spaceID, parentID string) (Page, error) {
	parent, err := s.repo.GetPage(ctx, orgID, parentID)
	if errors.Is(err, ErrNotFound) {
		return Page{}, ErrValidation
	}
	if err != nil {
		return Page{}, err
	}
	if parent.SpaceID != spaceID {
		return Page{}, ErrValidation
	}
	return parent, nil
}

// checkNewParent rejects a parent outside the page's own space and one that
// would create a cycle: the page itself or any of its descendants.
func (s *Service) checkNewParent(ctx context.Context, orgID string, page Page, parentID string) error {
	parent, err := s.parentInSpace(ctx, orgID, page.SpaceID, parentID)
	if err != nil {
		return err
	}
	cycle, err := s.repo.IsSelfOrAncestor(ctx, page.ID, parent.ID)
	if err != nil {
		return err
	}
	if cycle {
		return ErrValidation
	}
	return nil
}

func (s *Service) DeletePage(ctx context.Context, orgID, userID string, acc Access, id string) error {
	existing, err := s.repo.GetPage(ctx, orgID, id)
	if err != nil {
		return err
	}
	allowed, err := s.canEditOrDeletePage(ctx, orgID, userID, acc, existing, "manager")
	if err != nil {
		return err
	}
	if !allowed {
		return ErrForbidden
	}
	return s.repo.DeletePage(ctx, orgID, id)
}

// ─── Version history ─────────────────────────────────────────────────────────

func (s *Service) ListVersions(ctx context.Context, orgID, userID string, acc Access, pageID string, p pagination.Params) (pagination.Page[PageVersionSummary], error) {
	if _, err := s.GetPage(ctx, orgID, userID, acc, pageID); err != nil {
		return pagination.Page[PageVersionSummary]{}, err
	}
	return s.repo.ListVersions(ctx, pageID, p)
}

func (s *Service) GetVersion(ctx context.Context, orgID, userID string, acc Access, pageID string, version int) (PageVersionDetail, error) {
	if _, err := s.GetPage(ctx, orgID, userID, acc, pageID); err != nil {
		return PageVersionDetail{}, err
	}
	return s.repo.GetVersion(ctx, pageID, version)
}

// RestoreVersion copies an old version's content back onto the live page —
// itself a content change, so it goes through UpdatePage and appends yet
// another version row rather than rewriting history.
func (s *Service) RestoreVersion(ctx context.Context, orgID, userID string, acc Access, pageID string, version int) (Page, error) {
	existing, err := s.repo.GetPage(ctx, orgID, pageID)
	if err != nil {
		return Page{}, err
	}
	if !canEditPage(acc, userID, existing) {
		return Page{}, ErrForbidden
	}
	v, err := s.repo.GetVersion(ctx, pageID, version)
	if err != nil {
		return Page{}, err
	}
	searchText := extractText(v.Content)
	content := v.Content
	return s.repo.UpdatePage(ctx, orgID, pageID, &v.Title, &content, &searchText, nil, nil, false, nil, nil, nil, userID)
}

// ─── Comments ─────────────────────────────────────────────────────────────────

func (s *Service) ListComments(ctx context.Context, orgID, userID string, acc Access, pageID string) ([]CommentThread, error) {
	if _, err := s.GetPage(ctx, orgID, userID, acc, pageID); err != nil {
		return nil, err
	}
	return s.repo.ListComments(ctx, pageID)
}

func (s *Service) CreateComment(ctx context.Context, orgID, userID string, acc Access, pageID string, req CreateCommentRequest) (Comment, error) {
	if _, err := s.GetPage(ctx, orgID, userID, acc, pageID); err != nil {
		return Comment{}, err
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		return Comment{}, ErrValidation
	}
	return s.repo.CreateComment(ctx, pageID, userID, content, req.ParentID)
}

func (s *Service) UpdateComment(ctx context.Context, userID string, acc Access, id, content string) (Comment, error) {
	c, err := s.repo.GetComment(ctx, id)
	if err != nil {
		return Comment{}, err
	}
	if c.AuthorID != userID {
		return Comment{}, ErrForbidden
	}
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return Comment{}, ErrValidation
	}
	return s.repo.UpdateComment(ctx, id, trimmed)
}

func (s *Service) DeleteComment(ctx context.Context, userID string, acc Access, id string) error {
	c, err := s.repo.GetComment(ctx, id)
	if err != nil {
		return err
	}
	if c.AuthorID != userID && !acc.Moderate {
		return ErrForbidden
	}
	return s.repo.DeleteComment(ctx, id)
}

// ─── Templates ────────────────────────────────────────────────────────────────

func (s *Service) ListTemplates(ctx context.Context, orgID string) ([]Template, error) {
	return s.repo.ListTemplates(ctx, orgID)
}

func (s *Service) CreateTemplate(ctx context.Context, orgID, userID string, acc Access, req CreateTemplateRequest) (Template, error) {
	if !acc.Manage {
		return Template{}, ErrForbidden
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return Template{}, ErrValidation
	}
	return s.repo.CreateTemplate(ctx, orgID, name, req.Description, req.Content, userID)
}

func (s *Service) DeleteTemplate(ctx context.Context, orgID, userID string, acc Access, id string) error {
	tpl, err := s.repo.GetTemplate(ctx, orgID, id)
	if err != nil {
		return err
	}
	if tpl.OrgID == nil || *tpl.OrgID != orgID {
		return ErrForbidden // platform template, or another org's — not deletable here
	}
	isCreator := tpl.CreatedBy != nil && *tpl.CreatedBy == userID
	if !acc.Moderate && !isCreator {
		return ErrForbidden
	}
	return s.repo.DeleteTemplate(ctx, orgID, id)
}

// ─── Similarity (duplicate detection) ──────────────────────────────────────────

// similarityThreshold/similarityLimit match the defaults captures/journal/
// messaging already settled on for this same pg_trgm convention.
const (
	similarityThreshold = 0.3
	similarityLimit     = 5
)

// FindSimilarToPage flags other published pages that look like they cover
// the same ground as an existing page — call after creating or updating one
// so the caller (human or agent) sees likely duplicates immediately, no
// second round trip needed.
func (s *Service) FindSimilarToPage(ctx context.Context, orgID, userID string, acc Access, pageID string) ([]SimilarPage, error) {
	pd, err := s.GetPage(ctx, orgID, userID, acc, pageID)
	if err != nil {
		return nil, err
	}
	text := pd.Title + " " + extractText(pd.Content)
	ids, err := s.readableSpaceIDs(ctx, orgID, userID, acc)
	if err != nil {
		return nil, err
	}
	return s.repo.FindSimilarPages(ctx, orgID, ids, acc.Manage, &pageID, text, similarityThreshold, similarityLimit)
}

// readableSpaceIDs lists the spaces the caller passes canReadSpace for, so
// search and similarity queries cannot surface excerpts from project-private
// or non-enrolled course spaces.
func (s *Service) readableSpaceIDs(ctx context.Context, orgID, userID string, acc Access) ([]string, error) {
	spaces, err := s.ListSpaces(ctx, orgID, userID, acc)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(spaces))
	for i, sp := range spaces {
		ids[i] = sp.ID
	}
	return ids, nil
}

// FindSimilarByText checks freeform text (e.g. a draft title/summary before
// a page even exists) against the org's published wiki content.
func (s *Service) FindSimilarByText(ctx context.Context, orgID, userID string, acc Access, text string) ([]SimilarPage, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return []SimilarPage{}, nil
	}
	ids, err := s.readableSpaceIDs(ctx, orgID, userID, acc)
	if err != nil {
		return nil, err
	}
	return s.repo.FindSimilarPages(ctx, orgID, ids, acc.Manage, nil, text, similarityThreshold, similarityLimit)
}

// ─── Search ───────────────────────────────────────────────────────────────────

func (s *Service) Search(ctx context.Context, orgID, userID string, acc Access, query string, spaceSlug *string) ([]SearchResult, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return []SearchResult{}, nil
	}
	ids, err := s.readableSpaceIDs(ctx, orgID, userID, acc)
	if err != nil {
		return nil, err
	}
	return s.repo.Search(ctx, orgID, ids, q, spaceSlug)
}

// ─── OKF export/import (SPEC.md) ───────────────────────────────────────────

// GetPageOKF renders one page as an OKF v0.2 concept document. generated.by
// defaults to the human who last touched the native wiki row; a page last
// written through UpdatePageOKF (e.g. by the MCP connector) carries its own
// producer-declared `generated` in okf_metadata, which ToOKFMarkdown
// honors instead of this default.
func (s *Service) GetPageOKF(ctx context.Context, orgID, userID string, acc Access, id string) (string, error) {
	pd, err := s.GetPage(ctx, orgID, userID, acc, id)
	if err != nil {
		return "", err
	}
	actor := ActorForUser(pd.CreatedBy)
	if pd.UpdatedBy != nil {
		actor = ActorForUser(*pd.UpdatedBy)
	}
	return ToOKFMarkdown(pd.Page, pd.Breadcrumb, actor, nil)
}

// UpdatePageOKF parses an OKF concept document and applies it through the
// same UpdatePage path (and so the same RBAC/versioning) a native TipTap
// PATCH would use. The submitted frontmatter's `generated`/`sources`/
// `verified`/etc. are preserved verbatim in okf_metadata (see
// FromOKFMarkdown) — callers that want the edit attributed to an agent
// rather than the calling user set `generated.by` in the markdown they PUT.
func (s *Service) UpdatePageOKF(ctx context.Context, orgID, userID string, acc Access, id, markdown string) (Page, error) {
	title, status, okfMeta, content, err := FromOKFMarkdown(markdown)
	if err != nil {
		return Page{}, fmt.Errorf("%w: %s", ErrValidation, err)
	}
	stamped, err := StampGenerated(okfMeta, ActorForUser(userID))
	if err != nil {
		return Page{}, fmt.Errorf("%w: %s", ErrValidation, err)
	}
	req := UpdatePageRequest{Content: &content, OKFMetadata: &stamped, Status: status}
	if title != "" {
		req.Title = &title
	}
	return s.UpdatePage(ctx, orgID, userID, acc, id, req)
}

// GetSpaceOKFBundle renders every page a caller can read in a space as an
// OKF bundle: one .md file per page (path = slug.md, flat — page nesting is
// carried by index.md's structure per SPEC.md §8, not by subdirectories),
// plus a bundle index.md and log.md. Returned as a filename->content map so
// the caller can zip it however it likes.
func (s *Service) GetSpaceOKFBundle(ctx context.Context, orgID, userID string, acc Access, slug string) (map[string]string, error) {
	swt, err := s.GetSpace(ctx, orgID, userID, acc, slug)
	if err != nil {
		return nil, err
	}
	flat := FlattenTree(swt.Tree)

	pathIndex := PagePathIndex(swt.Tree)
	fileByID := map[string]string{}
	for _, n := range flat {
		fileByID[n.ID] = okfFilename(n.Slug)
	}
	resolveLink := func(href string) string {
		if id := LinkedPageID(href, swt.Space.Slug, pathIndex); id != "" {
			return fileByID[id]
		}
		return href
	}

	files := map[string]string{}
	pages := make([]Page, 0, len(flat))
	for _, n := range flat {
		p, err := s.repo.GetPage(ctx, orgID, n.ID)
		if err != nil {
			return nil, err
		}
		breadcrumb, err := s.repo.GetBreadcrumb(ctx, n.ID)
		if err != nil {
			return nil, err
		}
		actor := ActorForUser(p.CreatedBy)
		if p.UpdatedBy != nil {
			actor = ActorForUser(*p.UpdatedBy)
		}
		md, err := ToOKFMarkdown(p, breadcrumb, actor, resolveLink)
		if err != nil {
			return nil, err
		}
		files[okfFilename(n.Slug)] = md
		pages = append(pages, p)
	}
	files["index.md"] = BuildOKFIndex(swt.Space.Name, swt.Tree)
	files["log.md"] = BuildOKFLog(pages)
	return files, nil
}

// FlattenTree lists every node of a page tree, each parent before its children.
func FlattenTree(nodes []PageTreeNode) []PageTreeNode {
	var out []PageTreeNode
	for _, n := range nodes {
		out = append(out, n)
		out = append(out, FlattenTree(n.Children)...)
	}
	return out
}

// PagePathIndex maps each page's in-app path within its space — the slug chain
// the frontend's ROUTES.wikiPage puts after /wiki/{space}/ — to the page id.
func PagePathIndex(tree []PageTreeNode) map[string]string {
	idx := map[string]string{}
	var walk func(nodes []PageTreeNode, prefix string)
	walk = func(nodes []PageTreeNode, prefix string) {
		for _, n := range nodes {
			p := n.Slug
			if prefix != "" {
				p = prefix + "/" + n.Slug
			}
			idx[p] = n.ID
			walk(n.Children, p)
		}
	}
	walk(tree, "")
	return idx
}

// LinkedPageID resolves an in-app wiki link (/wiki/{space}/{slug}/... or its
// /edit/ variant; relative or absolute, any query or fragment) to the id of the
// page it opens in spaceSlug, or "" when it points anywhere else.
func LinkedPageID(href, spaceSlug string, pathIndex map[string]string) string {
	u, err := url.Parse(href)
	if err != nil {
		return ""
	}
	rest, ok := strings.CutPrefix(u.Path, "/wiki/"+spaceSlug+"/")
	if !ok {
		return ""
	}
	rest = strings.TrimSuffix(rest, "/")
	if id, ok := pathIndex[rest]; ok {
		return id
	}
	if page, ok := strings.CutPrefix(rest, "edit/"); ok {
		return pathIndex[page]
	}
	return ""
}

// ─── helpers ─────────────────────────────────────────────────────────────────

// extractText walks a TipTap/ProseMirror JSON document collecting every
// "text" leaf, for the search_text column. The schema is deliberately not
// modeled field-by-field (same treatment systemdesign gives Excalidraw's
// scene) — this only needs the text, not the formatting marks around it.
func extractText(content json.RawMessage) string {
	var node any
	if err := json.Unmarshal(content, &node); err != nil {
		return ""
	}
	var b strings.Builder
	walkText(node, &b)
	return strings.TrimSpace(b.String())
}

func walkText(node any, b *strings.Builder) {
	switch v := node.(type) {
	case map[string]any:
		if t, ok := v["text"].(string); ok {
			b.WriteString(t)
			b.WriteString(" ")
		}
		if children, ok := v["content"].([]any); ok {
			for _, c := range children {
				walkText(c, b)
			}
		}
	case []any:
		for _, c := range v {
			walkText(c, b)
		}
	}
}
