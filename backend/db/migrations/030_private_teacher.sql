ALTER TABLE public.organizations DROP CONSTRAINT organizations_org_type_check;
ALTER TABLE public.organizations ADD CONSTRAINT organizations_org_type_check CHECK (org_type IS NULL OR org_type IN ('school', 'college', 'university', 'bootcamp', 'corporate', 'tutor'));

ALTER TABLE public.homework DROP CONSTRAINT homework_kind_check;
ALTER TABLE public.homework
    ADD CONSTRAINT homework_kind_check CHECK (kind IN ('assignment', 'project', 'material')),
    ADD COLUMN for_everyone boolean DEFAULT true NOT NULL;

CREATE TABLE public.homework_students (
    homework_id uuid NOT NULL REFERENCES public.homework(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    PRIMARY KEY (homework_id, user_id)
);
CREATE INDEX homework_students_user_idx ON public.homework_students (user_id);

CREATE TABLE public.homework_opens (
    homework_id uuid NOT NULL REFERENCES public.homework(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    opened_at timestamptz DEFAULT now() NOT NULL,
    PRIMARY KEY (homework_id, user_id)
);
CREATE INDEX homework_opens_user_idx ON public.homework_opens (user_id);

ALTER TABLE public.session_credit_ledger DROP CONSTRAINT session_credit_ledger_reason_chk;
ALTER TABLE public.session_credit_ledger
    ADD CONSTRAINT session_credit_ledger_reason_chk CHECK (reason IN ('purchase', 'admin_grant', 'admin_revoke', 'booking', 'cancellation_refund', 'purchase_reversal', 'offline_payment')),
    ADD COLUMN amount_cents integer,
    ADD COLUMN currency text,
    ADD CONSTRAINT session_credit_ledger_payment_chk CHECK (
        (reason = 'offline_payment') = (amount_cents IS NOT NULL)
        AND (amount_cents IS NULL) = (currency IS NULL)
        AND (amount_cents IS NULL OR (amount_cents <> 0 AND sign(amount_cents) = sign(delta))));
