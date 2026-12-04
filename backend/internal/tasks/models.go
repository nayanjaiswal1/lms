package tasks

import "time"

type Energy string

const (
	EnergySharp Energy = "sharp"
	EnergyTired Energy = "tired"
)

type ChipKind string

const (
	ChipDeadline ChipKind = "deadline"
	ChipCategory ChipKind = "category"
	ChipDuration ChipKind = "duration"
	ChipVague    ChipKind = "vague"
)

type Chip struct {
	ID    string   `json:"id"`
	Kind  ChipKind `json:"kind"`
	Label string   `json:"label"`
	Value string   `json:"value,omitempty"`
}

type TaskStatus string

const (
	StatusInbox   TaskStatus = "inbox"
	StatusPlanned TaskStatus = "planned"
	StatusActive  TaskStatus = "active"
	StatusPaused  TaskStatus = "paused"
	StatusDone    TaskStatus = "done"
	StatusDecayed TaskStatus = "decayed"
)

var OpenStatuses = []TaskStatus{StatusInbox, StatusPlanned, StatusActive, StatusPaused}

type TaskKind string

const (
	KindTodo TaskKind = "todo"
	KindBuy  TaskKind = "buy"
)

type Task struct {
	ID     string     `json:"id"`
	Title  string     `json:"title"`
	Status TaskStatus `json:"status"`
	Kind   TaskKind   `json:"kind"`

	SourceEntryID *string  `json:"source_entry_id"`
	Rationale     string   `json:"rationale,omitempty"`
	Trigger       string   `json:"trigger,omitempty"`
	DurationMin   *int     `json:"duration_min,omitempty"`
	Deadline      string   `json:"deadline,omitempty"`
	Category      string   `json:"category,omitempty"`
	Vague         bool     `json:"vague,omitempty"`
	Chips         []Chip   `json:"chips,omitempty"`
	ResumeNote    string   `json:"resume_note,omitempty"`
	DependsOn     []string `json:"depends_on,omitempty"`
	CreatedAt     string   `json:"created_at,omitempty"`
	CompletedAt   string   `json:"completed_at,omitempty"`

	ScheduledStart string `json:"scheduled_start,omitempty"`

	Tags       []string `json:"tags,omitempty"`
	Body       string   `json:"body,omitempty"`
	Urgency    string   `json:"urgency,omitempty"`
	Importance string   `json:"importance,omitempty"`

	Links []TaskLink `json:"links,omitempty"`

	touchedAt      time.Time
	pinnedUntil    *time.Time
	planPosition   *int
	scheduledStart *time.Time
	revivedAt      *time.Time
	decayedAt      *time.Time
	userID         string
}

type NowResponse struct {
	Primary      *Task  `json:"primary"`
	Alternatives []Task `json:"alternatives"`
	Rationale    string `json:"rationale"`
}

type PatchResult struct {
	Task
	UnlockedTasks []Task `json:"unlocked_tasks,omitempty"`
}

var validStatuses = map[TaskStatus]bool{
	StatusInbox: true, StatusPlanned: true, StatusActive: true,
	StatusPaused: true, StatusDone: true, StatusDecayed: true,
}

type StuckReason string

const (
	StuckTooBig           StuckReason = "too_big"
	StuckNotSureItMatters StuckReason = "not_sure_it_matters"
	StuckDeadlineUnreal   StuckReason = "deadline_unreal"
	StuckCantFocus        StuckReason = "cant_focus"
)

type StuckResolution struct {
	Message string `json:"message"`
	Task    *Task  `json:"task,omitempty"`
}

type BreakdownStep struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	DurationMin *int   `json:"duration_min,omitempty"`
}

type BreakdownProposal struct {
	TaskID string          `json:"task_id"`
	Steps  []BreakdownStep `json:"steps"`
}

type PlanToday struct {
	Tasks      []Task `json:"tasks"`
	Cap        int    `json:"cap"`
	Throughput int    `json:"throughput"`
}

type WeeklyRecap struct {
	Completed int    `json:"completed"`
	Revived   int    `json:"revived"`
	Released  int    `json:"released"`
	Summary   string `json:"summary"`
}

type TaskPatch struct {
	Title       *string     `json:"title,omitempty"`
	Status      *TaskStatus `json:"status,omitempty"`
	Trigger     *string     `json:"trigger,omitempty"`
	DurationMin *int        `json:"duration_min,omitempty"`
	Deadline    *string     `json:"deadline,omitempty"`
	Category    *string     `json:"category,omitempty"`
	Chips       []Chip      `json:"chips,omitempty"`
	ResumeNote  *string     `json:"resume_note,omitempty"`

	Pinned *bool `json:"pinned,omitempty"`

	ScheduledStart *string `json:"scheduled_start,omitempty"`

	Tags       []string `json:"tags,omitempty"`
	Body       *string  `json:"body,omitempty"`
	Urgency    *string  `json:"urgency,omitempty"`
	Importance *string  `json:"importance,omitempty"`
}

type DayPlan struct {
	Date        string `json:"date"`
	Scheduled   []Task `json:"scheduled"`
	Unscheduled []Task `json:"unscheduled"`
}

type PlanTodayRequest struct {
	TaskIDs []string `json:"task_ids"`
}

type CaptureRequest struct {
	Raw  string   `json:"raw"`
	Kind TaskKind `json:"kind,omitempty"`
	Tags []string `json:"tags,omitempty"`
}

type StuckRequest struct {
	Reason StuckReason `json:"reason"`
}

type EnergyRequest struct {
	Energy Energy `json:"energy"`
}

type NowQuery struct {
	Energy       Energy
	AvailableMin *int
}

type BoardResponse struct {
	Tasks []Task `json:"tasks"`
}

type Quadrant string

const (
	QuadrantDoFirst   Quadrant = "do_first"
	QuadrantSchedule  Quadrant = "schedule"
	QuadrantDelegate  Quadrant = "delegate"
	QuadrantEliminate Quadrant = "eliminate"
)

type LinkTargetType string

const (
	LinkTargetTask         LinkTargetType = "task"
	LinkTargetDiaryEntry   LinkTargetType = "diary_entry"
	LinkTargetJournalEntry LinkTargetType = "journal_entry"
	LinkTargetProject      LinkTargetType = "project"
)

func validLinkTargetType(t LinkTargetType) bool {
	switch t {
	case LinkTargetTask, LinkTargetDiaryEntry, LinkTargetJournalEntry, LinkTargetProject:
		return true
	}
	return false
}

type TaskLink struct {
	ID           string         `json:"id"`
	SourceTaskID string         `json:"source_task_id"`
	TargetType   LinkTargetType `json:"target_type"`
	TargetID     string         `json:"target_id"`
	TargetLabel  string         `json:"target_label"`
	CreatedAt    string         `json:"created_at,omitempty"`
}

type TaskLinkCreateRequest struct {
	TargetType  LinkTargetType `json:"target_type"`
	TargetID    string         `json:"target_id"`
	TargetLabel string         `json:"target_label"`
}

type TemplateFieldKind string

const (
	TemplateFieldText     TemplateFieldKind = "text"
	TemplateFieldTextarea TemplateFieldKind = "textarea"
)

type TemplateField struct {
	ID    string            `json:"id"`
	Label string            `json:"label"`
	Kind  TemplateFieldKind `json:"kind"`
}

type TaskTemplate struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Fields    []TemplateField `json:"fields"`
	CreatedAt string          `json:"created_at,omitempty"`
}

type TemplateCreateRequest struct {
	Name   string          `json:"name"`
	Fields []TemplateField `json:"fields"`
}

type TemplateInstantiateRequest struct {
	Values map[string]string `json:"values"`
}
