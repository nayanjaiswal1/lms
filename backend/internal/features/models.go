package features

type FeatureConfig struct {
	OrgFeatures  []string                     `json:"orgFeatures"`
	Entitlements []string                     `json:"entitlements"`
	LockedInfo   map[string]LockedFeatureInfo `json:"lockedInfo"`
}

type LockedFeatureInfo struct {
	UnlockVia string `json:"unlock_via"`
	CTALabel  string `json:"cta_label"`
	Reason    string `json:"reason"`
}

type OrgFeatureFlag struct {
	Key        string `json:"key"`
	Enabled    bool   `json:"enabled"`
	Overridden bool   `json:"overridden"`

	Default bool `json:"default"`
}

type UserFeatureFlag struct {
	Key        string `json:"key"`
	Enabled    bool   `json:"enabled"`
	Overridden bool   `json:"overridden"`
}

type EntitledUser struct {
	UserID        string
	OrgID         string
	Email         string
	Name          string
	Timezone      string
	Notifications map[string]any
}
