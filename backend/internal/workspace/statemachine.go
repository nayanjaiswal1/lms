package workspace

type Machine map[string]map[string]bool

func (m Machine) Allowed(from, to string) bool { return m[from][to] }

func (m Machine) Next(from string) []string {
	out := make([]string, 0, len(m[from]))
	for to := range m[from] {
		out = append(out, to)
	}
	return out
}

func newMachine(edges map[string][]string) Machine {
	m := make(Machine, len(edges))
	for from, tos := range edges {
		m[from] = make(map[string]bool, len(tos))
		for _, to := range tos {
			m[from][to] = true
		}
	}
	return m
}

var ProjectStatusMachine = newMachine(map[string][]string{
	ProjectDraft:      {ProjectRecruiting, ProjectCancelled},
	ProjectRecruiting: {ProjectActive, ProjectCancelled},
	ProjectActive:     {ProjectPaused, ProjectCompleted, ProjectCancelled},
	ProjectPaused:     {ProjectActive, ProjectCancelled},
	ProjectCompleted:  {ProjectArchived},
	ProjectCancelled:  {ProjectArchived},
})

var BriefStatusMachine = newMachine(map[string][]string{
	BriefRaw:        {BriefClarifying},
	BriefClarifying: {BriefAgreed},
	BriefAgreed:     {BriefClarifying},
})

var DocStatusMachine = newMachine(map[string][]string{
	DocDraft:            {DocInReview},
	DocInReview:         {DocApproved, DocChangesRequested},
	DocChangesRequested: {DocInReview},
	DocApproved:         {DocInReview},
})

var WorkItemStatusMachine = newMachine(map[string][]string{
	ItemTodo:       {ItemInProgress, ItemBlocked, ItemWontDo},
	ItemInProgress: {ItemInReview, ItemBlocked, ItemWontDo},
	ItemInReview:   {ItemTesting, ItemInProgress, ItemBlocked, ItemWontDo},
	ItemTesting:    {ItemDone, ItemReopened, ItemBlocked},
	ItemBlocked:    {ItemTodo, ItemInProgress, ItemInReview, ItemTesting, ItemWontDo},
	ItemDone:       {ItemReopened},
	ItemReopened:   {ItemInProgress},
})

var HierarchyRules = map[string][]string{
	"":              {ItemTypeEpic, ItemTypeBug},
	ItemTypeEpic:    {ItemTypeFeature, ItemTypeBug},
	ItemTypeFeature: {ItemTypeTask, ItemTypeBug},
	ItemTypeTask:    {ItemTypeSubtask},
	ItemTypeBug:     {ItemTypeSubtask},
}

func ChildAllowed(parentType, childType string) bool {
	for _, t := range HierarchyRules[parentType] {
		if t == childType {
			return true
		}
	}
	return false
}

func IsRollupType(itemType string) bool {
	return itemType == ItemTypeEpic || itemType == ItemTypeFeature
}

func HasPath(edges map[string][]string, start, target string) bool {
	seen := map[string]bool{}
	stack := []string{start}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if n == target {
			return true
		}
		if seen[n] {
			continue
		}
		seen[n] = true
		stack = append(stack, edges[n]...)
	}
	return false
}
