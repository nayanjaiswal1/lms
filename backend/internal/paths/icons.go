package paths

// pathIcons is the allow-list of icon names a path or a group may use: Lucide icon names, so the frontend renders
// them without any uploaded file. Keep in step with PATH_ICONS in frontend/lib/paths/icons.ts.
var pathIcons = map[string]bool{
	"book-open": true, "brain": true, "briefcase": true, "calculator": true, "cloud": true, "code": true,
	"cpu": true, "database": true, "flame": true, "git-branch": true, "globe": true, "graduation-cap": true,
	"layers": true, "link": true, "list-checks": true, "lock": true, "map": true, "network": true,
	"puzzle": true, "rocket": true, "server": true, "settings": true, "shield": true, "sigma": true,
	"sparkles": true, "star": true, "target": true, "terminal": true, "trophy": true, "workflow": true,
}

const (
	maxGroupIcons = 100 // a roadmap has a few dozen groups; the cap only stops a runaway request
	maxGroupKey   = 200
)

// maxDurationDays caps a path's duration (three years); mirrors paths_duration_days_check.
const maxDurationDays = 1095

// validateIcons checks a path icon and a group-key → icon map against the allow-list. The returned map holds the
// message per bad field. An empty icon clears it.
func validateIcons(icon *string, groupIcons map[string]string) map[string]string {
	fields := map[string]string{}
	if icon != nil && *icon != "" && !pathIcons[*icon] {
		fields["icon"] = "icon is not an allowed icon name."
	}
	if len(groupIcons) > maxGroupIcons {
		fields["group_icons"] = "too many group icons."
	}
	for key, name := range groupIcons {
		if key == "" || len(key) > maxGroupKey {
			fields["group_icons"] = "group keys must be 1 to 200 characters."
		} else if name != "" && !pathIcons[name] {
			fields["group_icons"] = "a group icon is not an allowed icon name."
		}
	}
	return fields
}
