-- Email delivery log: one row per email.send job (written before the send, then
-- moved forward by the worker and the provider's webhooks), the suppression
-- list the sender checks first, and the raw webhook events (idempotency key).

CREATE TABLE email_log (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id              uuid REFERENCES organizations(id) ON DELETE SET NULL,
    job_id              text UNIQUE,
    to_email            citext NOT NULL,
    category            text NOT NULL CHECK (category IN ('transactional', 'marketing', 'broadcast')),
    template_key        text NOT NULL,
    subject             text NOT NULL DEFAULT '',
    provider            text,
    provider_message_id text,
    status              text NOT NULL DEFAULT 'queued'
                        CHECK (status IN ('queued', 'sent', 'delivered', 'bounced', 'complained', 'failed', 'suppressed')),
    error               text,
    created_at          timestamptz NOT NULL DEFAULT now(),
    sent_at             timestamptz,
    updated_at          timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX uq_email_log_provider_msg ON email_log (provider, provider_message_id)
    WHERE provider_message_id IS NOT NULL;
CREATE INDEX idx_email_log_listing ON email_log (created_at DESC, id DESC);
CREATE INDEX idx_email_log_status ON email_log (status, created_at DESC, id DESC);
CREATE INDEX idx_email_log_to ON email_log (to_email, created_at DESC);
CREATE INDEX idx_email_log_org ON email_log (org_id, created_at DESC) WHERE org_id IS NOT NULL;

-- org_id NULL = suppressed for every tenant (what a provider bounce produces).
CREATE TABLE email_suppressions (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          uuid REFERENCES organizations(id) ON DELETE CASCADE,
    email           citext NOT NULL,
    reason          text NOT NULL CHECK (reason IN ('hard_bounce', 'complaint', 'manual', 'unsubscribe')),
    source_event_id uuid,
    created_by      uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX uq_email_suppressions ON email_suppressions (COALESCE(org_id, '00000000-0000-0000-0000-000000000000'::uuid), email);
CREATE INDEX idx_email_suppressions_listing ON email_suppressions (created_at DESC, id DESC);

-- One row per provider webhook delivery; UNIQUE(provider, event_id) makes a
-- replay a no-op. soft_bounce rows are what the "suppress after 3" rule counts.
CREATE TABLE email_events (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    provider    text NOT NULL,
    event_id    text NOT NULL,
    event_type  text NOT NULL,
    email       citext NOT NULL,
    message_id  text,
    email_log_id uuid REFERENCES email_log(id) ON DELETE SET NULL,
    received_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (provider, event_id)
);

CREATE INDEX idx_email_events_soft ON email_events (email, received_at) WHERE event_type = 'soft_bounce';
CREATE INDEX idx_email_events_log ON email_events (email_log_id) WHERE email_log_id IS NOT NULL;
