package scim

import (
	"context"
	"net/http"
)

func withPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// principal is the authenticated token's org; authenticate guarantees it is set.
func principal(ctx context.Context) Principal {
	p, _ := ctx.Value(principalKey{}).(Principal)
	return p
}

func (h *Handler) serviceProviderConfig(w http.ResponseWriter, r *http.Request) {
	writeSCIM(w, http.StatusOK, map[string]any{
		"schemas":          []string{SchemaSPConfig},
		"documentationUri": "https://docs.mindforge.app/scim",
		"patch":            map[string]any{"supported": true},
		"bulk":             map[string]any{"supported": false, "maxOperations": 0, "maxPayloadSize": 0},
		"filter":           map[string]any{"supported": true, "maxResults": MaxPageSize},
		"changePassword":   map[string]any{"supported": false},
		"sort":             map[string]any{"supported": false},
		"etag":             map[string]any{"supported": false},
		"authenticationSchemes": []map[string]any{{
			"type": "oauthbearertoken", "name": "Bearer token", "primary": true,
			"description": "The organisation's SCIM token from Organisation settings → Authentication.",
		}},
		"meta": map[string]any{"resourceType": "ServiceProviderConfig", "location": h.svc.baseURL + "/ServiceProviderConfig"},
	})
}

func (h *Handler) resourceTypes(w http.ResponseWriter, r *http.Request) {
	rt := func(id, endpoint, schema string) map[string]any {
		return map[string]any{
			"schemas": []string{SchemaResType}, "id": id, "name": id, "endpoint": endpoint, "schema": schema,
			"meta": map[string]any{"resourceType": "ResourceType", "location": h.svc.baseURL + "/ResourceTypes/" + id},
		}
	}
	res := []map[string]any{rt("User", "/Users", SchemaUser), rt("Group", "/Groups", SchemaGroup)}
	list(w, res, len(res), 1, len(res))
}

func attr(name, typ string, required bool, uniqueness string) map[string]any {
	return map[string]any{
		"name": name, "type": typ, "multiValued": false, "required": required, "caseExact": false,
		"mutability": "readWrite", "returned": "default", "uniqueness": uniqueness,
	}
}

func (h *Handler) schemas(w http.ResponseWriter, r *http.Request) {
	complexAttr := func(name string, multi bool, subs ...map[string]any) map[string]any {
		return map[string]any{
			"name": name, "type": "complex", "multiValued": multi, "required": false, "mutability": "readWrite",
			"returned": "default", "uniqueness": "none", "subAttributes": subs,
		}
	}
	res := []map[string]any{
		{
			"schemas": []string{SchemaSchema}, "id": SchemaUser, "name": "User", "description": "An organisation member.",
			"attributes": []map[string]any{
				attr("userName", "string", true, "server"),
				attr("externalId", "string", false, "none"),
				attr("displayName", "string", false, "none"),
				complexAttr("name", false, attr("givenName", "string", false, "none"), attr("familyName", "string", false, "none"), attr("formatted", "string", false, "none")),
				complexAttr("emails", true, attr("value", "string", false, "none"), attr("primary", "boolean", false, "none")),
				attr("active", "boolean", false, "none"),
			},
			"meta": map[string]any{"resourceType": "Schema", "location": h.svc.baseURL + "/Schemas/" + SchemaUser},
		},
		{
			"schemas": []string{SchemaSchema}, "id": SchemaGroup, "name": "Group", "description": "An organisation group. Members are its students.",
			"attributes": []map[string]any{
				attr("displayName", "string", true, "none"),
				attr("externalId", "string", false, "none"),
				complexAttr("members", true, attr("value", "string", false, "none"), attr("display", "string", false, "none")),
			},
			"meta": map[string]any{"resourceType": "Schema", "location": h.svc.baseURL + "/Schemas/" + SchemaGroup},
		},
	}
	list(w, res, len(res), 1, len(res))
}
