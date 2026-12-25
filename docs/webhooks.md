# Outbound webhooks and product events

## Webhooks
Organization settings, Webhooks (permission `admin.manage_security`). Code: `backend/internal/webhooks`, tables
`webhook_endpoints` and `webhook_deliveries` (migration 013).

| Event | Fires when |
|---|---|
| `enrollment.created` | a row is added to `enrollments`, whichever feature adds it |
| `course.completed` | the last lesson of the learner's pinned release is completed (`enrollments.completed_at` is set) |
| `certificate.issued` | a course certificate is created |
| `payment.completed`, `payment.refunded` | `purchases.status` changes to that value |

Database triggers write the deliveries in the same transaction as the change, so an event is never sent for a
rolled-back change and no code path can forget to send one. The `webhooks.deliver` cron sends due rows every minute.

Requests follow the [Standard Webhooks](https://www.standardwebhooks.com) headers, so its libraries verify them:
`Webhook-Id` (the event id), `Webhook-Timestamp`, and `Webhook-Signature: v1,<base64 HMAC-SHA256 of "id.timestamp.body">`
keyed with the base64 part of the `whsec_` secret. Receivers must drop an id they have already handled: a replay
sends the same id again. Any 2xx answer is a success. Redirects are not followed. Failures retry after 1 min, 5 min,
30 min, 2 h, 6 h, 12 h and 24 h, then stay `failed` until someone presses Send again. Finished rows are kept 30 days.

### CRM and Zapier
No CRM-specific code. In Zapier pick "Webhooks by Zapier, Catch Hook", paste its address here, press Send test event,
then map `data.user.email`, `data.user.name` and `data.course.title` to a HubSpot or Salesforce contact step.

## Product events
`product_events_daily` (migration 014) counts `page.viewed`, `lesson.started`, `lesson.completed` and `quiz.submitted`
per organization, day and subject. It holds no user id, and page paths carry no query string (`pagevisits` rejects
them). `user_active_days` holds one row per learner per active day for DAU, MAU and retention. It goes with the
account (`ON DELETE CASCADE`). Both are purged after 730 days.
