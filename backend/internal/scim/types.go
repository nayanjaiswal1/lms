// Package scim is a SCIM 2.0 (RFC 7643/7644) server that lets an org's identity
// provider (Okta, Entra ID) provision and deprovision its members and map IdP
// groups to org groups. Each org holds one bearer token (tokens.go); every query
// is scoped to the org that token belongs to. Deprovisioning suspends the
// membership and never deletes anything.
package scim

import (
	"net/http"
	"strconv"
	"time"
)

// Schema URNs and the media type SCIM speaks.
const (
	SchemaUser     = "urn:ietf:params:scim:schemas:core:2.0:User"
	SchemaGroup    = "urn:ietf:params:scim:schemas:core:2.0:Group"
	SchemaList     = "urn:ietf:params:scim:api:messages:2.0:ListResponse"
	SchemaPatch    = "urn:ietf:params:scim:api:messages:2.0:PatchOp"
	SchemaError    = "urn:ietf:params:scim:api:messages:2.0:Error"
	SchemaSPConfig = "urn:ietf:params:scim:schemas:core:2.0:ServiceProviderConfig"
	SchemaResType  = "urn:ietf:params:scim:schemas:core:2.0:ResourceType"
	SchemaSchema   = "urn:ietf:params:scim:schemas:core:2.0:Schema"
	MediaType      = "application/scim+json"

	// MaxPageSize caps ?count=; DefaultPageSize applies when it is absent.
	MaxPageSize     = 200
	DefaultPageSize = 100

	// maxInlineMembers bounds the members array rendered on one Group.
	// ponytail: a group with more students than this shows its first
	// maxInlineMembers; the IdP's idempotent re-adds of the rest are harmless.
	maxInlineMembers = 1000
)

// Error is a SCIM protocol error; the handler renders it with Status and scimType.
type Error struct {
	Status   int
	ScimType string
	Detail   string
}

func (e *Error) Error() string { return "scim: " + e.Detail }

func errNotFound(what string) *Error {
	return &Error{Status: http.StatusNotFound, Detail: what + " not found."}
}
func errInvalid(scimType, detail string) *Error {
	return &Error{Status: http.StatusBadRequest, ScimType: scimType, Detail: detail}
}
func errConflict(scimType, detail string) *Error {
	return &Error{Status: http.StatusConflict, ScimType: scimType, Detail: detail}
}

// errorBody is the wire form of an Error.
func (e *Error) body() map[string]any {
	b := map[string]any{"schemas": []string{SchemaError}, "status": strconv.Itoa(e.Status), "detail": e.Detail}
	if e.ScimType != "" {
		b["scimType"] = e.ScimType
	}
	return b
}

// errLastOwner is returned when a deactivation would leave the org without an owner.
var errLastOwner = errConflict("mutability", "The last owner of the organisation cannot be deactivated.")

// Meta is the common resource metadata.
type Meta struct {
	ResourceType string    `json:"resourceType"`
	Created      time.Time `json:"created"`
	LastModified time.Time `json:"lastModified"`
	Location     string    `json:"location"`
}

// Email is one SCIM email value.
type Email struct {
	Value   string `json:"value"`
	Type    string `json:"type,omitempty"`
	Primary bool   `json:"primary"`
}

// Name is the SCIM complex name attribute.
type Name struct {
	Formatted  string `json:"formatted,omitempty"`
	GivenName  string `json:"givenName,omitempty"`
	FamilyName string `json:"familyName,omitempty"`
}

// User is the SCIM User resource as served.
type User struct {
	Schemas     []string `json:"schemas"`
	ID          string   `json:"id"`
	ExternalID  *string  `json:"externalId,omitempty"`
	UserName    string   `json:"userName"`
	Name        Name     `json:"name"`
	DisplayName string   `json:"displayName"`
	Emails      []Email  `json:"emails"`
	Active      bool     `json:"active"`
	Meta        Meta     `json:"meta"`
}

// MemberRef is one entry of a Group's members array.
type MemberRef struct {
	Value   string `json:"value"`
	Ref     string `json:"$ref,omitempty"`
	Display string `json:"display,omitempty"`
	Type    string `json:"type"`
}

// Group is the SCIM Group resource as served.
type Group struct {
	Schemas     []string    `json:"schemas"`
	ID          string      `json:"id"`
	ExternalID  *string     `json:"externalId,omitempty"`
	DisplayName string      `json:"displayName"`
	Members     []MemberRef `json:"members,omitempty"`
	Meta        Meta        `json:"meta"`
}

// ListResponse is a SCIM list envelope.
type ListResponse struct {
	Schemas      []string `json:"schemas"`
	TotalResults int      `json:"totalResults"`
	StartIndex   int      `json:"startIndex"`
	ItemsPerPage int      `json:"itemsPerPage"`
	Resources    any      `json:"Resources"`
}
