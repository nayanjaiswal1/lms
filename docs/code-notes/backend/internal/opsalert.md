# backend/internal/opsalert

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## http.go

### `type HTTPHandler`

HTTPHandler serves the platform-admin alert-rule routes.

### `func NewHTTPHandler`

NewHTTPHandler builds the handler.

### `func (HTTPHandler) RegisterRoutes`

RegisterRoutes mounts /api/admin/ops-alert-rules. The parent router must
already have RequireAuth and RequireCSRF applied.

## rules.go

### `type Rule`

Rule is one ops_alert_rules row.

### `var ErrInvalidRule`

ErrInvalidRule marks a rule that failed boundary validation.

### `func (Service) Rule`

Rule returns the handler's own rule, falling back to the '*' default row.

### `func (Service) ListRules`

ListRules returns all rules, default first.

### `func (Rule) Validate`

Validate checks a rule's bounds (mirrors the table CHECK constraints).

### `func (Service) UpsertRule`

UpsertRule validates and saves a rule.

## service.go

### `package`

Package opsalert turns job-system failures into in-app (and, for high
severity, email) notifications for operators: dead-letter jobs, health-check
findings and a daily digest. Frequency is controlled per handler by the
ops_alert_rules table (see docs/ops-alerts.md).

### `const DefaultRuleHandler, AdminJobsLink, TypeJobDead, ...`

DefaultRuleHandler is the ops_alert_rules key used for any handler
without its own row.

AdminJobsLink is the existing platform-admin jobs UI route.

emailSendHandler duplicates handlers.HandlerEmailSend (import cycle:
handlers imports this package). Dead email.send alerts never email.

### `const SeverityLow, SeverityNormal, SeverityHigh`

Severity values stored in ops_alert_rules.severity.

### `type Alert`

Alert is one operator notification, fanned out to recipients by Service.

### `type Service`

Service sends operator alerts.

### `func NewService`

NewService builds the alert Service.

### `func (Service) OnJobDead`

OnJobDead is a jobs.DeadLetterHook body (register via Registry.OnAnyDead).
It never returns an error: failures are logged so the worker is unaffected.

### `func (Service) onJobDead`

Alerting on a dead email.send by email would loop when SMTP is the problem.

### `func (Service) NotifyPlatformAdmins`

NotifyPlatformAdmins sends alert to every active super admin.

### `func (Service) NotifyOrgAdmins`

NotifyOrgAdmins sends alert to the owners/admins of orgID.

### `func (Service) recipients`

recipients resolves who to alert: an org's admin.manage_org holders, or
(orgID nil) all super admins, each attributed to their oldest active org
because notifications.org_id is NOT NULL. Super admins without any org are
skipped with a warning.

## service_test.go

### `func TestStormEmitsOneStormAlertInsteadOfPerJob`

Only deaths before the threshold was crossed may have produced per-job alerts.
