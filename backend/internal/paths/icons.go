package paths

var pathIcons = map[string]bool{
	"book-open": true, "brain": true, "briefcase": true, "calculator": true, "cloud": true, "code": true,
	"cpu": true, "database": true, "flame": true, "git-branch": true, "globe": true, "graduation-cap": true,
	"layers": true, "link": true, "list-checks": true, "lock": true, "map": true, "network": true,
	"puzzle": true, "rocket": true, "server": true, "settings": true, "shield": true, "sigma": true,
	"sparkles": true, "star": true, "target": true, "terminal": true, "trophy": true, "workflow": true,
}

const (
	maxGroupIcons = 100
	maxGroupKey   = 200
)

const maxDurationDays = 1095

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
