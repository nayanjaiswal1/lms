ALTER TABLE public.session_credit_ledger DROP CONSTRAINT session_credit_ledger_payment_chk;
UPDATE public.session_credit_ledger
   SET note = left(concat_ws(' ', note, '(paid ' || amount_cents || ' ' || currency || ' minor units)'), 500),
       reason = CASE WHEN delta > 0 THEN 'admin_grant' ELSE 'admin_revoke' END
 WHERE reason = 'offline_payment';
ALTER TABLE public.session_credit_ledger
    DROP COLUMN currency,
    DROP COLUMN amount_cents,
    DROP CONSTRAINT session_credit_ledger_reason_chk,
    ADD CONSTRAINT session_credit_ledger_reason_chk CHECK (reason IN ('purchase', 'admin_grant', 'admin_revoke', 'booking', 'cancellation_refund', 'purchase_reversal'));

DROP TABLE public.homework_opens;
DROP TABLE public.homework_students;
UPDATE public.homework SET kind = 'assignment' WHERE kind = 'material';
ALTER TABLE public.homework
    DROP COLUMN for_everyone,
    DROP CONSTRAINT homework_kind_check,
    ADD CONSTRAINT homework_kind_check CHECK (kind IN ('assignment', 'project'));

UPDATE public.organizations SET org_type = NULL WHERE org_type = 'tutor';
ALTER TABLE public.organizations DROP CONSTRAINT organizations_org_type_check;
ALTER TABLE public.organizations ADD CONSTRAINT organizations_org_type_check CHECK (org_type IS NULL OR org_type IN ('school', 'college', 'university', 'bootcamp', 'corporate'));
