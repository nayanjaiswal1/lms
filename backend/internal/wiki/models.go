package wiki

import (
	"encoding/json"
	"time"
)

type Space struct {
	ID          string    `json:"id"`
	OrgID       string    `json:"org_id"`
	CourseID    *string   `json:"course_id,omitempty"`
	ProjectID   *string   `json:"project_id,omitempty"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description,omitempty"`
	Icon        *string   `json:"icon,omitempty"`
	Visibility  string    `json:"visibility"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type SpaceWithTree struct {
	Space
	Tree []PageTreeNode `json:"tree"`
}

type PageTreeNode struct {
	ID         string         `json:"id"`
	ParentID   *string        `json:"parent_id,omitempty"`
	Title      string         `json:"title"`
	Slug       string         `json:"slug"`
	Emoji      *string        `json:"emoji,omitempty"`
	OrderIndex int            `json:"order_index"`
	Status     string         `json:"status"`
	Children   []PageTreeNode `json:"children"`
}

type Page struct {
	ID         string          `json:"id"`
	SpaceID    string          `json:"space_id"`
	ParentID   *string         `json:"parent_id,omitempty"`
	Title      string          `json:"title"`
	Slug       string          `json:"slug"`
	Content    json.RawMessage `json:"content"`
	OrderIndex int             `json:"order_index"`
	Status     string          `json:"status"`
	Emoji      *string         `json:"emoji,omitempty"`
	Version    int             `json:"version"`
	CreatedBy  string          `json:"created_by"`
	UpdatedBy  *string         `json:"updated_by,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`

	OKFMetadata json.RawMessage `json:"okf_metadata,omitempty"`
}

type BreadcrumbItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Slug  string `json:"slug"`
}

type PageDetail struct {
	Page
	SpaceSlug  string           `json:"space_slug"`
	SpaceName  string           `json:"space_name"`
	Breadcrumb []BreadcrumbItem `json:"breadcrumb"`
	Comments   []CommentThread  `json:"comments"`
}

type PageVersionSummary struct {
	Version int       `json:"version"`
	Title   string    `json:"title"`
	SavedBy string    `json:"saved_by"`
	SavedAt time.Time `json:"saved_at"`
}

type PageVersionDetail struct {
	PageVersionSummary
	Content json.RawMessage `json:"content"`
}

type Comment struct {
	ID        string    `json:"id"`
	PageID    string    `json:"page_id"`
	ParentID  *string   `json:"parent_id,omitempty"`
	AuthorID  string    `json:"author_id"`
	Content   string    `json:"content"`
	Deleted   bool      `json:"deleted"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CommentThread struct {
	Comment
	Replies []Comment `json:"replies"`
}

type Template struct {
	ID          string          `json:"id"`
	OrgID       *string         `json:"org_id,omitempty"`
	Name        string          `json:"name"`
	Description *string         `json:"description,omitempty"`
	Content     json.RawMessage `json:"content"`
	CreatedBy   *string         `json:"created_by,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

type SearchResult struct {
	PageID    string    `json:"page_id"`
	Title     string    `json:"title"`
	SpaceName string    `json:"space_name"`
	SpaceSlug string    `json:"space_slug"`
	Excerpt   string    `json:"excerpt"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateSpaceRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Icon        *string `json:"icon"`
	Visibility  string  `json:"visibility"`
	CourseID    *string `json:"course_id"`
}

type UpdateSpaceRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Icon        *string `json:"icon"`
	Visibility  *string `json:"visibility"`
}

type CreatePageRequest struct {
	Title      string  `json:"title"`
	ParentID   *string `json:"parent_id"`
	Emoji      *string `json:"emoji"`
	TemplateID *string `json:"template_id"`
}

type UpdatePageRequest struct {
	Title      *string          `json:"title"`
	Content    *json.RawMessage `json:"content"`
	Status     *string          `json:"status"`
	Emoji      *string          `json:"emoji"`
	OrderIndex *int             `json:"order_index"`
	ParentID   *string          `json:"parent_id"`

	ClearParent bool             `json:"clear_parent"`
	OKFMetadata *json.RawMessage `json:"okf_metadata"`
}

type CreateCommentRequest struct {
	Content  string  `json:"content"`
	ParentID *string `json:"parent_id"`
}

type UpdateCommentRequest struct {
	Content string `json:"content"`
}

type CreateTemplateRequest struct {
	Name        string          `json:"name"`
	Description *string         `json:"description"`
	Content     json.RawMessage `json:"content"`
}
