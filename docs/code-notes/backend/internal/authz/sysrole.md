# backend/internal/authz/sysrole

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## sysrole.go

### `package`

Package sysrole is the single writer that keeps user_roles in step with
org_members.role. Every org membership insert or label change calls Sync in
the same transaction, so a member's RBAC permission set always contains the
system role mapped from their label.

It lives in its own leaf package (pgx only) rather than in authz because
authz imports auth, and auth is one of the callers.

### `type Execer`

Execer is satisfied by *pgxpool.Pool, *pgx.Conn and pgx.Tx.

### `const OwnerRole`

OwnerRole is the system role only an org_members.role = 'owner' holds, on top
of tenant_admin. It carries admin.manage_security and is never assignable
through the RBAC admin: the member label is its only source.

### `var byLabel`

byLabel maps an org_members.role label to the names of the system roles
(roles.is_system = true) it grants.

### `func Sync`

Sync grants userID the system roles mapped from newLabel in orgID and, when
the label changed, revokes the ones mapped from prevLabel that newLabel does
not also map to (owner -> admin keeps tenant_admin, drops org_owner). Any
other role the user holds (custom roles, extra system roles assigned through
the RBAC admin) is left untouched. Pass prevLabel "" for a brand-new
membership. Idempotent.

## sysrole_db_test.go

### `func TestSync_LabelChangeSwapsMappedRoleAndKeepsExtras`

Idempotent.

### `func TestSync_OwnerAddsOrgOwnerOnTopOfTenantAdmin`

Demotion drops org_owner (and with it admin.manage_security) but keeps tenant_admin.
