package gitlab

import "time"

const (
	AuthKindOAuth = "oauth"
	AuthKindPAT   = "pat"
)

const (
	TierFree     = "free"
	TierPremium  = "premium"
	TierUltimate = "ultimate"
)

const (
	InstallationStatusPending = "pending"
	InstallationStatusActive  = "active"
	InstallationStatusError   = "error"
	InstallationStatusRevoked = "revoked"
	InstallationStatusExpired = "expired"
)

const (
	ConnectionStatusActive  = "active"
	ConnectionStatusExpired = "expired"
	ConnectionStatusRevoked = "revoked"
)

const (
	OAuthPurposeInstallation = "installation"
	OAuthPurposeConnection   = "connection"
)

type GitlabInstallation struct {
	ID                   string
	OrgID                string
	Name                 string
	IsDefault            bool
	BaseURL              string
	Tier                 string
	GitlabUserID         *int64
	GitlabUsername       *string
	AccessTokenEnc       []byte
	AccessTokenExpiresAt *time.Time
	RefreshTokenEnc      []byte
	AuthKind             string
	OAuthClientID        *string
	OAuthClientSecretEnc []byte
	RootGroupID          *int64
	RootGroupPath        *string
	WebhookSecretEnc     []byte
	WebhookMode          string
	Status               string
	LastError            *string
	LastVerifiedAt       *time.Time
	CreatedBy            *string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type GitlabConnection struct {
	ID                   string
	OrgID                string
	UserID               string
	GitlabUserID         int64
	GitlabUsername       string
	GitlabEmail          *string
	AvatarURL            *string
	AccessTokenEnc       []byte
	AccessTokenExpiresAt *time.Time
	RefreshTokenEnc      []byte
	Scopes               []string
	Status               string
	LastUsedAt           *time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
	RevokedAt            *time.Time
}

type GitlabOAuthState struct {
	State                string
	OrgID                string
	UserID               string
	Purpose              string
	CodeVerifier         string
	BaseURL              *string
	OAuthClientID        *string
	OAuthClientSecretEnc []byte
	RedirectTo           *string

	Name           *string
	InstallationID *string
	ExpiresAt      time.Time
	CreatedAt      time.Time
}

type InstallationStatusView struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	IsDefault      bool       `json:"is_default"`
	Connected      bool       `json:"connected"`
	BaseURL        string     `json:"base_url,omitempty"`
	Tier           string     `json:"tier,omitempty"`
	AuthKind       string     `json:"auth_kind,omitempty"`
	Status         string     `json:"status,omitempty"`
	GitlabUsername string     `json:"gitlab_username,omitempty"`
	HasOAuthApp    bool       `json:"has_oauth_app"`
	LastError      *string    `json:"last_error,omitempty"`
	LastVerifiedAt *time.Time `json:"last_verified_at,omitempty"`
	CreatedAt      *time.Time `json:"created_at,omitempty"`
}

type StatusView struct {
	Installations []InstallationStatusView `json:"installations"`
	Connection    ConnectionStatusView     `json:"connection"`
}

type GitlabOrgConfig struct {
	OrgID                string    `json:"org_id"`
	AllowProjectOverride bool      `json:"allow_project_override"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type ConnectionStatusView struct {
	Connected      bool       `json:"connected"`
	GitlabUsername string     `json:"gitlab_username,omitempty"`
	Status         string     `json:"status,omitempty"`
	Scopes         []string   `json:"scopes,omitempty"`
	LastUsedAt     *time.Time `json:"last_used_at,omitempty"`
	CreatedAt      *time.Time `json:"created_at,omitempty"`
}

const (
	AssignmentStatusDraft    = "draft"
	AssignmentStatusActive   = "active"
	AssignmentStatusArchived = "archived"
)

const (
	VisibilityPrivate  = "private"
	VisibilityInternal = "internal"
)

const (
	ProvisionPending      = "pending"
	ProvisionProvisioning = "provisioning"
	ProvisionReady        = "ready"
	ProvisionFailed       = "failed"
)

const (
	MemberRoleLead   = "lead"
	MemberRoleMember = "member"
)

const (
	SyncStatusPending  = "pending"
	SyncStatusSynced   = "synced"
	SyncStatusFailed   = "failed"
	SyncStatusRemoving = "removing"
)

const (
	AccessLevelReporter   = 20
	AccessLevelDeveloper  = 30
	AccessLevelMaintainer = 40
)

type ProjectAssignment struct {
	ID    string `json:"id"`
	OrgID string `json:"org_id"`

	GroupID             *string `json:"group_id"`
	GroupName           *string `json:"group_name"`
	CourseID            *string `json:"course_id,omitempty"`
	LabID               *string `json:"lab_id,omitempty"`
	Title               string  `json:"title"`
	Slug                string  `json:"slug"`
	Description         *string `json:"description,omitempty"`
	TemplateProjectID   *int64  `json:"template_project_id,omitempty"`
	TemplateProjectPath *string `json:"template_project_path,omitempty"`
	GitlabGroupID       *int64  `json:"gitlab_group_id,omitempty"`
	GitlabGroupPath     *string `json:"gitlab_group_path,omitempty"`

	InstallationID       *string    `json:"installation_id,omitempty"`
	Visibility           string     `json:"visibility"`
	RequiredApprovals    int        `json:"required_approvals"`
	ProtectDefaultBranch bool       `json:"protect_default_branch"`
	DefaultBranch        string     `json:"default_branch"`
	StartsAt             *time.Time `json:"starts_at,omitempty"`
	DueAt                *time.Time `json:"due_at,omitempty"`
	Status               string     `json:"status"`
	CreatedBy            string     `json:"created_by"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

type AssignmentPatch struct {
	Title                *string    `json:"title"`
	Description          *string    `json:"description"`
	Visibility           *string    `json:"visibility"`
	RequiredApprovals    *int       `json:"required_approvals"`
	ProtectDefaultBranch *bool      `json:"protect_default_branch"`
	DefaultBranch        *string    `json:"default_branch"`
	StartsAt             *time.Time `json:"starts_at"`
	DueAt                *time.Time `json:"due_at"`
}

type ProjectTeam struct {
	ID                string     `json:"id"`
	OrgID             string     `json:"org_id"`
	AssignmentID      string     `json:"assignment_id"`
	Name              string     `json:"name"`
	Slug              string     `json:"slug"`
	GitlabProjectID   *int64     `json:"gitlab_project_id,omitempty"`
	GitlabProjectPath *string    `json:"gitlab_project_path,omitempty"`
	GitlabWebURL      *string    `json:"gitlab_web_url,omitempty"`
	GitlabHookID      *int64     `json:"gitlab_hook_id,omitempty"`
	PagesURL          *string    `json:"pages_url,omitempty"`
	ProvisionStatus   string     `json:"provision_status"`
	ProvisionError    *string    `json:"provision_error,omitempty"`
	ProvisionedAt     *time.Time `json:"provisioned_at,omitempty"`
	CreatedBy         *string    `json:"created_by,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type ProjectTeamMember struct {
	TeamID            string     `json:"team_id"`
	UserID            string     `json:"user_id"`
	AssignmentID      string     `json:"assignment_id"`
	Role              string     `json:"role"`
	GitlabAccessLevel int        `json:"gitlab_access_level"`
	SyncStatus        string     `json:"sync_status"`
	SyncError         *string    `json:"sync_error,omitempty"`
	SyncedAt          *time.Time `json:"synced_at,omitempty"`
	AddedBy           *string    `json:"added_by,omitempty"`
	AddedAt           time.Time  `json:"added_at"`

	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
}

const (
	MRStateOpened = "opened"
	MRStateMerged = "merged"
	MRStateClosed = "closed"
	MRStateLocked = "locked"
)

const (
	IssueStateOpened = "opened"
	IssueStateClosed = "closed"
)

const (
	ReviewKindComment       = "comment"
	ReviewKindApproval      = "approval"
	ReviewKindChangeRequest = "change_request"
)

const (
	WebhookEventReceived   = "received"
	WebhookEventDispatched = "dispatched"
	WebhookEventIgnored    = "ignored"
	WebhookEventFailed     = "failed"
)

type GitlabCommit struct {
	ID                 string
	OrgID              string
	TeamID             string
	SHA                string
	Branch             *string
	AuthorGitlabUserID *int64
	UserID             *string
	AuthorEmail        *string
	AuthorName         *string
	Message            *string
	Additions          *int
	Deletions          *int
	FilesChanged       *int
	IsMerge            bool
	CommittedAt        *time.Time
	RecordedAt         time.Time
}

type GitlabMergeRequest struct {
	ID                 string
	OrgID              string
	TeamID             string
	MRIID              int64
	MRID               *int64
	Title              string
	Description        *string
	State              string
	SourceBranch       *string
	TargetBranch       *string
	AuthorGitlabUserID *int64
	AuthorUserID       *string
	WebURL             *string
	ApprovalsCount     int
	ChangesCount       *int
	OpenedAt           *time.Time
	MergedAt           *time.Time
	ClosedAt           *time.Time
	UpdatedAt          time.Time

	AIReviewedAt *time.Time
}

type GitlabMRReview struct {
	ID                   string
	MergeRequestID       string
	ReviewerGitlabUserID *int64
	ReviewerUserID       *string
	Kind                 string
	NoteID               int64
	Body                 *string
	FilePath             *string
	CreatedAt            time.Time
}

type GitlabPipeline struct {
	ID              string
	OrgID           string
	TeamID          string
	PipelineID      int64
	SHA             *string
	Ref             *string
	Status          string
	WebURL          *string
	DurationSeconds *int
	StartedAt       *time.Time
	FinishedAt      *time.Time
	UpdatedAt       time.Time
}

type GitlabIssue struct {
	ID                   string
	OrgID                string
	TeamID               string
	IssueIID             int64
	IssueID              *int64
	Title                string
	State                string
	MilestoneID          *int64
	CheckpointID         *string
	AssigneeGitlabUserID *int64
	AssigneeUserID       *string
	Weight               *int
	Labels               []string
	GLCreatedAt          *time.Time
	GLClosedAt           *time.Time
	UpdatedAt            time.Time
}

type GitlabWebhookEvent struct {
	ID          string
	OrgID       string
	ProjectID   *int64
	EventType   string
	EventUUID   string
	Payload     []byte
	Status      string
	Error       *string
	ReceivedAt  time.Time
	ProcessedAt *time.Time
}

type TeamActivityCommit struct {
	SHA         string     `json:"sha"`
	Message     *string    `json:"message"`
	AuthorName  *string    `json:"author_name"`
	CommittedAt *time.Time `json:"committed_at"`
}

type TeamActivityMergeRequest struct {
	Title          string  `json:"title"`
	State          string  `json:"state"`
	WebURL         *string `json:"web_url"`
	ApprovalsCount int     `json:"approvals_count"`
}

type TeamActivityPipeline struct {
	Status string  `json:"status"`
	WebURL *string `json:"web_url"`
}

type TeamActivityView struct {
	Commits       []TeamActivityCommit       `json:"commits"`
	MergeRequests []TeamActivityMergeRequest `json:"merge_requests"`
	Pipeline      *TeamActivityPipeline      `json:"pipeline"`
}

type ContributionRow struct {
	UserID       string     `json:"user_id"`
	Name         string     `json:"name"`
	Email        string     `json:"email"`
	CommitCount  int        `json:"commit_count"`
	Additions    int        `json:"additions"`
	Deletions    int        `json:"deletions"`
	LastCommitAt *time.Time `json:"last_commit_at,omitempty"`
	IsFreeRider  bool       `json:"is_free_rider"`
}

type TeamContributionsView struct {
	TeamID        string            `json:"team_id"`
	Contributions []ContributionRow `json:"contributions"`
}

type LeaderboardRow struct {
	Rank        int    `json:"rank"`
	UserID      string `json:"user_id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	TeamID      string `json:"team_id"`
	TeamName    string `json:"team_name"`
	CommitCount int    `json:"commit_count"`
	Additions   int    `json:"additions"`
	Deletions   int    `json:"deletions"`
}

type AssignmentLeaderboardView struct {
	AssignmentID string           `json:"assignment_id"`
	Leaderboard  []LeaderboardRow `json:"leaderboard"`
}

type BurndownCheckpoint struct {
	CheckpointID string     `json:"checkpoint_id"`
	Title        string     `json:"title"`
	Position     int        `json:"position"`
	DueAt        *time.Time `json:"due_at,omitempty"`
	TotalIssues  int        `json:"total_issues"`
	OpenIssues   int        `json:"open_issues"`
	ClosedIssues int        `json:"closed_issues"`
}

type AssignmentBurndownView struct {
	AssignmentID string               `json:"assignment_id"`
	Checkpoints  []BurndownCheckpoint `json:"checkpoints"`
}

type TeamDashboardSummary struct {
	TeamID               string              `json:"team_id"`
	TeamName             string              `json:"team_name"`
	MemberCount          int                 `json:"member_count"`
	CommitCount          int                 `json:"commit_count"`
	OpenMRCount          int                 `json:"open_mr_count"`
	MergedMRCount        int                 `json:"merged_mr_count"`
	LatestPipelineStatus *string             `json:"latest_pipeline_status,omitempty"`
	FreeRiderCount       int                 `json:"free_rider_count"`
	Members              []ProjectTeamMember `json:"members"`
	Activity             TeamActivityView    `json:"activity"`
}

type AssignmentDashboardView struct {
	AssignmentID string                 `json:"assignment_id"`
	Teams        []TeamDashboardSummary `json:"teams"`
}

const (
	CheckpointStatusOpen      = "open"
	CheckpointStatusSubmitted = "submitted"
	CheckpointStatusApproved  = "approved"
	CheckpointStatusMerged    = "merged"
	CheckpointStatusGraded    = "graded"
)

const (
	CIStatusNone     = "none"
	CIStatusPending  = "pending"
	CIStatusRunning  = "running"
	CIStatusSuccess  = "success"
	CIStatusFailed   = "failed"
	CIStatusCanceled = "canceled"
)

const (
	CheckpointKindRequirementDoc     = "requirement_doc"
	CheckpointKindDesignReview       = "design_review"
	CheckpointKindArchitectureReview = "architecture_review"
	CheckpointKindMRReview           = "mr_review"
	CheckpointKindMilestone          = "milestone"
)

var ValidCheckpointKinds = map[string]bool{
	CheckpointKindRequirementDoc:     true,
	CheckpointKindDesignReview:       true,
	CheckpointKindArchitectureReview: true,
	CheckpointKindMRReview:           true,
	CheckpointKindMilestone:          true,
}

type ProjectCheckpoint struct {
	ID                 string     `json:"id"`
	OrgID              string     `json:"org_id"`
	AssignmentID       string     `json:"assignment_id"`
	Title              string     `json:"title"`
	Description        *string    `json:"description,omitempty"`
	Position           int        `json:"position"`
	DueAt              *time.Time `json:"due_at,omitempty"`
	Weight             int        `json:"weight"`
	RequiresMR         bool       `json:"requires_mr"`
	RequiresCIPass     bool       `json:"requires_ci_pass"`
	Kind               string     `json:"kind"`
	AllowLate          bool       `json:"allow_late"`
	LatePenaltyPercent int        `json:"late_penalty_percent"`
	GitlabMilestoneID  *int64     `json:"gitlab_milestone_id,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type CheckpointPatch struct {
	Title              *string    `json:"title"`
	Description        *string    `json:"description"`
	DueAt              *time.Time `json:"due_at"`
	Weight             *int       `json:"weight"`
	RequiresMR         *bool      `json:"requires_mr"`
	RequiresCIPass     *bool      `json:"requires_ci_pass"`
	Kind               *string    `json:"kind"`
	AllowLate          *bool      `json:"allow_late"`
	LatePenaltyPercent *int       `json:"late_penalty_percent"`
}

type ProjectDesignProposal struct {
	ID           string    `json:"id"`
	OrgID        string    `json:"org_id"`
	CheckpointID string    `json:"checkpoint_id"`
	TeamID       string    `json:"team_id"`
	SubmittedBy  string    `json:"submitted_by"`
	Title        string    `json:"title"`
	Description  *string   `json:"description,omitempty"`
	Link         *string   `json:"link,omitempty"`
	IsAccepted   bool      `json:"is_accepted"`
	CreatedAt    time.Time `json:"created_at"`
}

type DesignProposalView struct {
	ProjectDesignProposal
	VoteCount int  `json:"vote_count"`
	MyVote    bool `json:"my_vote"`
}

type FileOwnershipRow struct {
	FilePath     string  `json:"file_path"`
	AuthorUserID *string `json:"author_user_id,omitempty"`
	AuthorName   string  `json:"author_name,omitempty"`
	ChangeCount  int     `json:"change_count"`
}

type TeamOwnershipView struct {
	TeamID string             `json:"team_id"`
	Files  []FileOwnershipRow `json:"files"`
}

type AssignmentOwnershipView struct {
	AssignmentID string              `json:"assignment_id"`
	Teams        []TeamOwnershipView `json:"teams"`
}

type ProjectTeamCheckpoint struct {
	ID                        string     `json:"id"`
	OrgID                     string     `json:"org_id"`
	TeamID                    string     `json:"team_id"`
	CheckpointID              string     `json:"checkpoint_id"`
	MRIID                     *int64     `json:"mr_iid,omitempty"`
	MRID                      *int64     `json:"mr_id,omitempty"`
	MRWebURL                  *string    `json:"mr_web_url,omitempty"`
	MRState                   *string    `json:"mr_state,omitempty"`
	ApprovalsCount            int        `json:"approvals_count"`
	CIStatus                  string     `json:"ci_status"`
	CIPipelineID              *int64     `json:"ci_pipeline_id,omitempty"`
	SnapshotSHA               *string    `json:"snapshot_sha,omitempty"`
	SnapshotAt                *time.Time `json:"snapshot_at,omitempty"`
	IsLate                    bool       `json:"is_late"`
	LateCommitCount           int        `json:"late_commit_count"`
	Score                     *float64   `json:"score,omitempty"`
	RawScore                  *float64   `json:"raw_score,omitempty"`
	LatePenaltyAppliedPercent int        `json:"late_penalty_applied_percent"`
	Feedback                  *string    `json:"feedback,omitempty"`
	GradedBy                  *string    `json:"graded_by,omitempty"`
	GradedAt                  *time.Time `json:"graded_at,omitempty"`
	Status                    string     `json:"status"`
	CreatedAt                 time.Time  `json:"created_at"`
	UpdatedAt                 time.Time  `json:"updated_at"`
}

const MaxCheckpointScore = 100

type GradePatch struct {
	Score    float64 `json:"score"`
	Feedback *string `json:"feedback"`
}

type CheckpointWithSubmissions struct {
	ProjectCheckpoint
	Submissions []ProjectTeamCheckpoint `json:"submissions"`
}

type MyCheckpointRow struct {
	CheckpointID   string     `json:"checkpoint_id"`
	Title          string     `json:"title"`
	Description    *string    `json:"description,omitempty"`
	Position       int        `json:"position"`
	DueAt          *time.Time `json:"due_at,omitempty"`
	Weight         int        `json:"weight"`
	RequiresMR     bool       `json:"requires_mr"`
	RequiresCIPass bool       `json:"requires_ci_pass"`
	Kind           string     `json:"kind"`
	MRWebURL       *string    `json:"mr_web_url,omitempty"`
	MRState        *string    `json:"mr_state,omitempty"`
	ApprovalsCount *int       `json:"approvals_count,omitempty"`
	CIStatus       *string    `json:"ci_status,omitempty"`
	Score          *float64   `json:"score,omitempty"`
	Feedback       *string    `json:"feedback,omitempty"`
	Status         *string    `json:"status,omitempty"`

	RequiredApprovals int `json:"required_approvals"`
}

type MyProjectCheckpointsView struct {
	TeamID      string            `json:"team_id"`
	Checkpoints []MyCheckpointRow `json:"checkpoints"`
}

const (
	OriginalityStatusPending  = "pending"
	OriginalityStatusRunning  = "running"
	OriginalityStatusComplete = "complete"
	OriginalityStatusFailed   = "failed"
)

const (
	HandoffModeFork     = "fork"
	HandoffModeTransfer = "transfer"
)

const (
	HandoffStatusPending  = "pending"
	HandoffStatusRunning  = "running"
	HandoffStatusComplete = "complete"
	HandoffStatusFailed   = "failed"
)

type ProjectOriginalityReport struct {
	ID           string     `json:"id"`
	OrgID        string     `json:"org_id"`
	AssignmentID string     `json:"assignment_id"`
	Status       string     `json:"status"`
	TeamsScanned int        `json:"teams_scanned"`
	FilesScanned int        `json:"files_scanned"`
	Error        *string    `json:"error,omitempty"`
	RequestedBy  *string    `json:"requested_by,omitempty"`
	RequestedAt  time.Time  `json:"requested_at"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
}

type ProjectOriginalityMatch struct {
	ID           string  `json:"id"`
	ReportID     string  `json:"report_id"`
	TeamAID      string  `json:"team_a_id"`
	TeamBID      *string `json:"team_b_id,omitempty"`
	FilePathA    string  `json:"file_path_a"`
	FilePathB    string  `json:"file_path_b"`
	Similarity   float64 `json:"similarity"`
	MatchedLines *int    `json:"matched_lines,omitempty"`
	Sample       *string `json:"sample,omitempty"`
}

type OriginalityReportView struct {
	ProjectOriginalityReport
	Matches []ProjectOriginalityMatch `json:"matches"`
}

type ProjectHandoff struct {
	ID                  string     `json:"id"`
	OrgID               string     `json:"org_id"`
	TeamID              string     `json:"team_id"`
	UserID              string     `json:"user_id"`
	Mode                string     `json:"mode"`
	TargetNamespaceID   *int64     `json:"target_namespace_id,omitempty"`
	TargetNamespacePath *string    `json:"target_namespace_path,omitempty"`
	NewProjectID        *int64     `json:"new_project_id,omitempty"`
	NewWebURL           *string    `json:"new_web_url,omitempty"`
	Status              string     `json:"status"`
	Error               *string    `json:"error,omitempty"`
	RequestedAt         time.Time  `json:"requested_at"`
	CompletedAt         *time.Time `json:"completed_at,omitempty"`
}

type HandoffRequest struct {
	UserID              string `json:"user_id"`
	Mode                string `json:"mode"`
	TargetNamespaceID   int64  `json:"target_namespace_id"`
	TargetNamespacePath string `json:"target_namespace_path"`
}
