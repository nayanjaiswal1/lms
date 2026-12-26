package cohort

import (
	"cmp"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/groups"
	"github.com/nayanjaiswal1/kit/httputil"
)

const maxMarks = 1000

type Handler struct {
	svc    *Service
	groups *groups.Service
}

func New(svc *Service, groupsSvc *groups.Service) *Handler {
	return &Handler{svc: svc, groups: groupsSvc}
}

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/api/public/showcase/{orgSlug}", h.showcase)
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	member, mentor, head := h.groups.RequireAccess(groups.LevelMember), h.groups.RequireAccess(groups.LevelMentor), h.groups.RequireAccess(groups.LevelHead)

	const g = "/api/groups/{" + groups.URLParamGroup + "}"
	const hw = g + "/homework/{homeworkID}"
	r.With(member).Get(g+"/homework", with(h, h.listHomework))
	r.With(mentor).Post(g+"/homework", with(h, h.createHomework))
	r.With(member).Get(hw, with(h, h.homeworkDetail))
	r.With(mentor).Put(hw, with(h, h.updateHomework))
	r.With(mentor).Delete(hw, with(h, h.deleteHomework))
	r.With(member).Put(hw+"/submission", with(h, h.submit))
	r.With(member).Put(hw+"/submission/showcase", with(h, h.requestShowcase))
	r.With(mentor).Get(hw+"/submissions", with(h, h.submissions))
	r.With(mentor).Get(hw+"/recipients", with(h, h.recipients))
	r.With(mentor).Put(hw+"/submissions/{submissionID}/grade", with(h, h.grade))
	r.With(mentor).Put(hw+"/submissions/{submissionID}/showcase", with(h, h.approveShowcase))
	r.With(mentor).Post(hw+"/peer-reviews", with(h, h.allocate))
	r.With(member).Put(hw+"/peer-reviews/{reviewID}", with(h, h.review))
	r.With(member).Put(hw+"/peer-reviews/{reviewID}/helpful", with(h, h.helpful))

	r.With(member).Get(g+"/sessions/{sessionID}/attendance", with(h, h.attendance))
	r.With(mentor).Put(g+"/sessions/{sessionID}/attendance", with(h, h.markAttendance))
	r.With(member).Post(g+"/sessions/{sessionID}/check-in", with(h, h.checkIn))

	r.With(member).Get(g+"/grades", with(h, h.grades))
	r.With(head).Put(g+"/grading", with(h, h.saveGrading))

	r.With(head).Get(g+"/admissions", with(h, h.form))
	r.With(head).Put(g+"/admissions", with(h, h.saveForm))
	r.With(head).Get(g+"/applications", with(h, h.applications))
	r.With(head).Put(g+"/applications/{applicationID}/points", with(h, h.scoreText))
	r.With(head).Put(g+"/applications/{applicationID}/decision", with(h, h.decide))

	r.Get("/api/admissions", with(h, h.openAdmissions))
	r.Get("/api/admissions/{groupID}", with(h, h.applicantForm))
	r.Post("/api/admissions/{groupID}", with(h, h.apply))
	r.Delete("/api/admissions/{groupID}", with(h, h.withdraw))

	r.Get("/api/mentor-sessions/{sessionID}/action-items", with(h, h.sessionItems))
	r.Post("/api/mentor-sessions/{sessionID}/action-items", with(h, h.addItem))
	r.Get("/api/me/action-items", with(h, h.myItems))
	r.Patch("/api/action-items/{itemID}", with(h, h.setItemStatus))
}

var writeErr = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:        {Status: http.StatusNotFound, Message: "Not found."},
	groups.ErrNotFound: {Status: http.StatusNotFound, Message: "Group not found."},
	ErrClosed:          {Status: http.StatusConflict, Message: "The due date has passed."},
	ErrGraded:          {Status: http.StatusConflict, Message: "This work is already graded, so it can't change."},
	ErrHasSubmissions:  {Status: http.StatusConflict, Message: "Students already handed in work, so this homework can't be deleted."},
	ErrTooManyPoints:   {Status: http.StatusUnprocessableEntity, Message: "The score is higher than the maximum."},
	ErrNoPeerReview:    {Status: http.StatusConflict, Message: "Peer review is off for this homework."},
	ErrStillOpen:       {Status: http.StatusConflict, Message: "Wait until the due date before you assign reviewers."},
	ErrNotRequested:    {Status: http.StatusConflict, Message: "The student hasn't asked to show this work."},
	ErrAlreadyApplied:  {Status: http.StatusConflict, Message: "You already applied to this group."},
	ErrAdmissionsShut:  {Status: http.StatusConflict, Message: "This group doesn't take applications now."},
	ErrBadTransition:   {Status: http.StatusConflict, Message: "This application already has a final decision."},
	ErrAlreadyMember:   {Status: http.StatusConflict, Message: "You are already in this group."},
	ErrSessionClosed:   {Status: http.StatusConflict, Message: "This works only around the time of the session."},
	ErrNotStudent:      {Status: http.StatusForbidden, Message: "Only students of this group can do this."},
	ErrForbidden:       {Status: http.StatusForbidden, Message: "You can't do this for yourself."},
}, "Something went wrong.", func(w http.ResponseWriter, err error) bool {
	var f FieldError
	if !errors.As(err, &f) {
		return false
	}
	httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, f)
	return true
})

type call struct {
	org, user, group string
	staff, viewAs    bool
	r                *http.Request
}

func (c call) param(name string) string { return chi.URLParam(c.r, name) }

type none struct{}

var done = map[string]bool{"ok": true}

func with[T any](_ *Handler, fn func(call, T) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := auth.RequireClaims(w, r)
		if !ok {
			return
		}
		params := chi.RouteContext(r.Context()).URLParams
		for i, v := range params.Values {
			if params.Keys[i] != "*" && v != "" && uuid.Validate(v) != nil {
				writeErr(w, ErrNotFound)
				return
			}
		}
		var in T
		if _, empty := any(in).(none); !empty && !httputil.DecodeJSON(w, r, &in) {
			return
		}
		out, err := fn(call{org: claims.OrgID, user: claims.UserID, group: chi.URLParam(r, groups.URLParamGroup), viewAs: claims.ViewAs != nil, staff: groups.LevelFromContext(r.Context()) >= groups.LevelMentor, r: r}, in)
		if err != nil {
			writeErr(w, err)
			return
		}
		httputil.WriteJSON(w, http.StatusOK, out)
	}
}

func (h *Handler) showcase(w http.ResponseWriter, r *http.Request) {
	name, items, err := h.svc.Showcase(r.Context(), chi.URLParam(r, "orgSlug"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"org_name": name, "items": items})
}

func (h *Handler) listHomework(c call, _ none) (any, error) {
	items, err := h.svc.ListHomework(c.r.Context(), c.group, c.user, c.staff)
	return map[string]any{"items": items}, err
}

func (h *Handler) createHomework(c call, in HomeworkInput) (any, error) {
	id, err := h.svc.SaveHomework(c.r.Context(), c.org, c.group, c.user, "", in)
	return map[string]string{"id": id}, err
}

func (h *Handler) updateHomework(c call, in HomeworkInput) (any, error) {
	id, err := h.svc.SaveHomework(c.r.Context(), c.org, c.group, c.user, c.param("homeworkID"), in)
	return map[string]string{"id": id}, err
}

func (h *Handler) deleteHomework(c call, _ none) (any, error) {
	return done, h.svc.DeleteHomework(c.r.Context(), c.group, c.param("homeworkID"))
}

func (h *Handler) homeworkDetail(c call, _ none) (any, error) {
	d, err := h.svc.Detail(c.r.Context(), c.group, c.param("homeworkID"), c.user, c.staff)
	if err != nil || c.staff || c.viewAs || d.Homework.MyOpenedAt != nil {
		return d, err
	}
	return d, h.svc.MarkOpened(c.r.Context(), d.Homework.ID, c.user)
}

func (h *Handler) recipients(c call, _ none) (any, error) {
	items, err := h.svc.Recipients(c.r.Context(), c.group, c.param("homeworkID"))
	return map[string]any{"items": items}, err
}

type submitInput struct {
	Body    string `json:"body"`
	LinkURL string `json:"link_url"`
}

func (h *Handler) submit(c call, in submitInput) (any, error) {
	return done, h.svc.Submit(c.r.Context(), c.group, c.param("homeworkID"), c.user, in.Body, in.LinkURL)
}

type toggle struct {
	On bool `json:"on"`
}

func (h *Handler) requestShowcase(c call, in toggle) (any, error) {
	return done, h.svc.RequestShowcase(c.r.Context(), c.group, c.param("homeworkID"), c.user, in.On)
}

func (h *Handler) approveShowcase(c call, in toggle) (any, error) {
	return done, h.svc.ApproveShowcase(c.r.Context(), c.org, c.group, c.param("homeworkID"), c.param("submissionID"), c.user, in.On)
}

func (h *Handler) submissions(c call, _ none) (any, error) {
	items, err := h.svc.Submissions(c.r.Context(), c.group, c.param("homeworkID"))
	return map[string]any{"items": items}, err
}

type gradeInput struct {
	Score    float64 `json:"score"`
	Feedback string  `json:"feedback"`
}

func (h *Handler) grade(c call, in gradeInput) (any, error) {
	return done, h.svc.Grade(c.r.Context(), c.org, c.group, c.param("homeworkID"), c.param("submissionID"), c.user, in.Score, in.Feedback)
}

func (h *Handler) allocate(c call, _ none) (any, error) {
	return h.svc.AllocateReviews(c.r.Context(), c.group, c.param("homeworkID"))
}

type reviewInput struct {
	Rating   int    `json:"rating"`
	Feedback string `json:"feedback"`
}

func (h *Handler) review(c call, in reviewInput) (any, error) {
	return done, h.svc.Review(c.r.Context(), c.group, c.param("homeworkID"), c.param("reviewID"), c.user, in.Rating, in.Feedback)
}

func (h *Handler) helpful(c call, in toggle) (any, error) {
	return done, h.svc.MarkHelpful(c.r.Context(), c.group, c.param("homeworkID"), c.param("reviewID"), c.user, in.On)
}

func (c call) ownOnly() string {
	if c.staff {
		return ""
	}
	return c.user
}

func (h *Handler) attendance(c call, _ none) (any, error) {
	items, err := h.svc.Attendance(c.r.Context(), c.group, c.param("sessionID"), c.ownOnly())
	return map[string]any{"items": items, "can_mark": c.staff}, err
}

type marksInput struct {
	Marks []Mark `json:"marks"`
}

func (h *Handler) markAttendance(c call, in marksInput) (any, error) {
	if len(in.Marks) == 0 || len(in.Marks) > maxMarks {
		return nil, FieldError{"marks": "Send 1 to 1000 marks."}
	}
	for _, m := range in.Marks {
		if uuid.Validate(m.UserID) != nil {
			return nil, ErrNotStudent
		}
	}
	return done, h.svc.MarkAttendance(c.r.Context(), c.org, c.group, c.param("sessionID"), c.user, in.Marks)
}

type checkInInput struct {
	Leaving bool `json:"leaving"`
}

func (h *Handler) checkIn(c call, in checkInInput) (any, error) {
	return done, h.svc.CheckIn(c.r.Context(), c.group, c.param("sessionID"), c.user, in.Leaving)
}

func (h *Handler) grades(c call, _ none) (any, error) {
	grading, err := h.svc.Grading(c.r.Context(), c.group)
	if err != nil {
		return nil, err
	}
	items, err := h.svc.Grades(c.r.Context(), c.group, c.ownOnly())
	if !c.staff {
		for i := range items {
			items[i].Risks = []string{}
		}
	}
	return map[string]any{"grading": grading, "items": items, "is_staff": c.staff}, err
}

func (h *Handler) saveGrading(c call, in Grading) (any, error) {
	return in, h.svc.SaveGrading(c.r.Context(), c.org, c.group, c.user, in)
}

func (h *Handler) form(c call, _ none) (any, error) {
	return h.svc.Form(c.r.Context(), c.group)
}

func (h *Handler) saveForm(c call, in AdmissionForm) (any, error) {
	return done, h.svc.SaveForm(c.r.Context(), c.org, c.group, c.user, in)
}

func (h *Handler) applications(c call, _ none) (any, error) {
	page, err := strconv.Atoi(cmp.Or(httputil.QueryStr(c.r, "page"), "1"))
	if err != nil || page < 1 || page > 10000 {
		return nil, FieldError{"page": "Unknown page."}
	}
	items, total, err := h.svc.Applications(c.r.Context(), c.group, httputil.QueryStr(c.r, "status"), httputil.QueryStr(c.r, "q"), page)
	return map[string]any{"items": items, "total": total, "page_size": applicationsPage}, err
}

type pointsInput struct {
	Points map[string]int `json:"points"`
}

func (h *Handler) scoreText(c call, in pointsInput) (any, error) {
	return done, h.svc.ScoreText(c.r.Context(), c.group, c.param("applicationID"), in.Points)
}

type decisionInput struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

func (h *Handler) decide(c call, in decisionInput) (any, error) {
	return done, h.svc.Decide(c.r.Context(), c.org, c.group, c.param("applicationID"), c.user, in.Status, in.Note)
}

func (h *Handler) openAdmissions(c call, _ none) (any, error) {
	items, err := h.svc.OpenAdmissions(c.r.Context(), c.org, c.user)
	return map[string]any{"items": items}, err
}

func (h *Handler) applicantForm(c call, _ none) (any, error) {
	return h.svc.ApplicantForm(c.r.Context(), c.org, c.group)
}

type applyInput struct {
	Motivation string            `json:"motivation"`
	Answers    map[string]string `json:"answers"`
}

func (h *Handler) apply(c call, in applyInput) (any, error) {
	return done, h.svc.Apply(c.r.Context(), c.org, c.group, c.user, in.Motivation, in.Answers)
}

func (h *Handler) withdraw(c call, _ none) (any, error) {
	return done, h.svc.Withdraw(c.r.Context(), c.org, c.group, c.user)
}

func (h *Handler) sessionItems(c call, _ none) (any, error) {
	items, err := h.svc.SessionItems(c.r.Context(), c.org, c.param("sessionID"), c.user)
	return map[string]any{"items": items}, err
}

type itemInput struct {
	OwnerID     string `json:"owner_id"`
	Description string `json:"description"`
	DueOn       string `json:"due_on"`
}

func (h *Handler) addItem(c call, in itemInput) (any, error) {
	if uuid.Validate(in.OwnerID) != nil {
		return nil, FieldError{"owner_id": "Choose who does this."}
	}
	return done, h.svc.AddItem(c.r.Context(), c.org, c.param("sessionID"), c.user, in.OwnerID, in.Description, in.DueOn)
}

func (h *Handler) myItems(c call, _ none) (any, error) {
	items, err := h.svc.MyItems(c.r.Context(), c.org, c.user)
	return map[string]any{"items": items}, err
}

type statusInput struct {
	Status string `json:"status"`
}

func (h *Handler) setItemStatus(c call, in statusInput) (any, error) {
	return done, h.svc.SetItemStatus(c.r.Context(), c.org, c.param("itemID"), c.user, in.Status)
}
