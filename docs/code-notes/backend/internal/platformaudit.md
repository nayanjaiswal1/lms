# backend/internal/platformaudit

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## audit.go

### `package`

Package platformaudit is the single writer and reader of platform_audit_logs,
the org-less trail of every platform staff mutation.

Every mutation behind RequirePlatformStaff / RequirePlatformRole calls Record
with the same transaction as the change itself, so a change and its audit row
commit or roll back together.

### `type Execer`

Execer is satisfied by *pgxpool.Pool and pgx.Tx.

### `const TargetUser, TargetOrg, TargetPlanLimit, ...`

Target types: the kind of thing an entry's TargetID names.

### `type Entry`

Entry is one audit row. Before/After are marshalled to JSON and may be nil.
A target-user entry sets TargetType = TargetUser and TargetID = the user id.

### `func Record`

Record inserts e. Pass the open transaction of the change being audited.

## list.go

### `type Row`

Row is one audit entry as shown in the viewer.

### `type Filter`

Filter narrows a listing; zero fields are ignored. From is inclusive, To exclusive.

### `type Repo`

Repo reads platform_audit_logs.

### `func (Repo) List`

List pages newest-first.

### `func (Repo) Actions`

Actions returns the distinct action names, for the viewer's filter dropdown.
