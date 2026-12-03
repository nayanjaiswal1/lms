package scim

import (
	"encoding/json"
	"regexp"
	"strings"
)

// PatchRequest is an RFC 7644 PatchOp body.
type PatchRequest struct {
	Schemas    []string  `json:"schemas"`
	Operations []PatchOp `json:"Operations"`
}

// PatchOp is one operation. Op is matched case-insensitively (Entra sends "Add").
type PatchOp struct {
	Op    string          `json:"op"`
	Path  string          `json:"path"`
	Value json.RawMessage `json:"value"`
}

func (o PatchOp) op() string { return strings.ToLower(strings.TrimSpace(o.Op)) }

func (r PatchRequest) validate() *Error {
	if len(r.Operations) == 0 {
		return errInvalid("invalidSyntax", "A PatchOp needs at least one operation.")
	}
	for _, o := range r.Operations {
		switch o.op() {
		case "add", "replace", "remove":
		default:
			return errInvalid("invalidSyntax", "Unknown patch op "+o.Op+".")
		}
	}
	return nil
}

// optString is a string that records whether it was supplied, and whether it was cleared.
type optString struct {
	Set   bool
	Value *string
}

func some(s string) optString { return optString{Set: true, Value: &s} }

// UserChanges is what a PUT or PATCH asks to change on a user. Attributes the
// server does not manage (roles, enterprise extension, phone numbers, ...) are
// ignored rather than rejected: IdPs send them on every sync.
type UserChanges struct {
	UserName    *string
	ExternalID  optString
	DisplayName *string // displayName or name.formatted
	GivenName   *string
	FamilyName  *string
	Active      *bool
}

// applyUserOp folds one patch operation into c.
func (c *UserChanges) applyUserOp(o PatchOp) *Error {
	if strings.TrimSpace(o.Path) == "" {
		if o.op() == "remove" {
			return errInvalid("noTarget", "A remove operation needs a path.")
		}
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(o.Value, &obj); err != nil {
			return errInvalid("invalidValue", "A pathless operation needs an object value.")
		}
		for k, v := range obj {
			if err := c.setUserAttr(k, v, false); err != nil {
				return err
			}
		}
		return nil
	}
	return c.setUserAttr(o.Path, o.Value, o.op() == "remove")
}

func (c *UserChanges) setUserAttr(path string, raw json.RawMessage, remove bool) *Error {
	path = strings.ToLower(strings.TrimSpace(path))
	path = strings.TrimPrefix(path, strings.ToLower(SchemaUser)+":")
	str := func() (string, *Error) {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return "", errInvalid("invalidValue", "Expected a string for "+path+".")
		}
		return s, nil
	}
	switch path {
	case "active":
		if remove {
			return nil
		}
		b, err := parseBool(raw)
		if err != nil {
			return err
		}
		c.Active = &b
	case "username":
		if remove {
			return errInvalid("mutability", "userName is required.")
		}
		s, err := str()
		if err != nil {
			return err
		}
		c.UserName = &s
	case "externalid":
		if remove {
			c.ExternalID = optString{Set: true}
			return nil
		}
		s, err := str()
		if err != nil {
			return err
		}
		c.ExternalID = optString{Set: true, Value: &s}
	case "displayname", "name.formatted":
		if remove {
			return nil
		}
		s, err := str()
		if err != nil {
			return err
		}
		c.DisplayName = &s
	case "name.givenname", "name.familyname":
		if remove {
			return nil
		}
		s, err := str()
		if err != nil {
			return err
		}
		if path == "name.givenname" {
			c.GivenName = &s
		} else {
			c.FamilyName = &s
		}
	case "name":
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(raw, &obj); err != nil {
			return errInvalid("invalidValue", "Expected an object for name.")
		}
		for k, v := range obj {
			if err := c.setUserAttr("name."+k, v, remove); err != nil {
				return err
			}
		}
	}
	return nil
}

// parseBool accepts true/false and the strings "true"/"false" (Entra sends "False").
func parseBool(raw json.RawMessage) (bool, *Error) {
	var b bool
	if err := json.Unmarshal(raw, &b); err == nil {
		return b, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "true":
			return true, nil
		case "false":
			return false, nil
		}
	}
	return false, errInvalid("invalidValue", "active must be true or false.")
}

// GroupChanges is what a PUT or PATCH asks to change on a group. Members are
// org_members ids (the SCIM user ids). Replace swaps the whole student set.
type GroupChanges struct {
	DisplayName *string
	ExternalID  optString
	Add         []string
	Remove      []string
	RemoveAll   bool
	Replace     *[]string
}

var memberFilterPath = regexp.MustCompile(`(?i)^members\[\s*value\s+eq\s+"([^"]+)"\s*\]$`)

type memberValue struct {
	Value string `json:"value"`
}

func memberIDs(raw json.RawMessage) ([]string, *Error) {
	if len(raw) == 0 || string(raw) == "null" {
		return []string{}, nil
	}
	var list []memberValue
	if err := json.Unmarshal(raw, &list); err != nil {
		var one memberValue
		if err2 := json.Unmarshal(raw, &one); err2 != nil {
			return nil, errInvalid("invalidValue", "members must be a list of {\"value\": id}.")
		}
		list = []memberValue{one}
	}
	out := make([]string, 0, len(list))
	for _, m := range list {
		out = append(out, m.Value)
	}
	return out, nil
}

func (c *GroupChanges) applyGroupOp(o PatchOp) *Error {
	path := strings.TrimSpace(o.Path)
	if path == "" {
		if o.op() == "remove" {
			return errInvalid("noTarget", "A remove operation needs a path.")
		}
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(o.Value, &obj); err != nil {
			return errInvalid("invalidValue", "A pathless operation needs an object value.")
		}
		for k, v := range obj {
			if err := c.applyGroupOp(PatchOp{Op: o.Op, Path: k, Value: v}); err != nil {
				return err
			}
		}
		return nil
	}
	if m := memberFilterPath.FindStringSubmatch(path); m != nil {
		if o.op() != "remove" {
			return errInvalid("invalidPath", "A members filter path is only valid with remove.")
		}
		c.Remove = append(c.Remove, m[1])
		return nil
	}
	switch strings.ToLower(path) {
	case "displayname":
		if o.op() == "remove" {
			return errInvalid("mutability", "displayName is required.")
		}
		var s string
		if err := json.Unmarshal(o.Value, &s); err != nil {
			return errInvalid("invalidValue", "Expected a string for displayName.")
		}
		c.DisplayName = &s
	case "externalid":
		if o.op() == "remove" {
			c.ExternalID = optString{Set: true}
			return nil
		}
		var s string
		if err := json.Unmarshal(o.Value, &s); err != nil {
			return errInvalid("invalidValue", "Expected a string for externalId.")
		}
		c.ExternalID = optString{Set: true, Value: &s}
	case "members":
		ids, err := memberIDs(o.Value)
		if err != nil {
			return err
		}
		switch o.op() {
		case "add":
			c.Add = append(c.Add, ids...)
		case "replace":
			c.Replace = &ids
		case "remove":
			if len(ids) == 0 {
				c.RemoveAll = true
			} else {
				c.Remove = append(c.Remove, ids...)
			}
		}
	}
	return nil
}
