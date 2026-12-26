import type { Metadata } from "next";
import Link from "next/link";

import { LegalPage } from "@/components/legal/legal-page";
import {
  dpaContactEmail,
  GRIEVANCE_ACK_HOURS,
  GRIEVANCE_RESOLVE_DAYS,
  grievanceContact,
  SECURITY_REPLY_DAYS,
  securityContactEmail,
  SERVICE_NOTE,
  supportContactEmail,
} from "@/lib/legal-constants";
import { pageMeta } from "@/lib/seo";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = pageMeta("Contact", "How to reach MindForge for help, security reports and privacy requests.");

export default function ContactPage() {
  const support = supportContactEmail();
  const security = securityContactEmail();
  const grievance = grievanceContact();
  const dpa = dpaContactEmail();

  return (
    <LegalPage description="Every address below reaches a person. No sign-in needed." title="Contact">
      <h2>Help with your account, courses or billing</h2>
      {support ? (
        <p>
          Email <a href={`mailto:${support}`}>{support}</a>. Signed in? You can also open a ticket from the{" "}
          <Link href={ROUTES.SUPPORT}>Support</Link> page, which keeps the whole conversation in one place.
        </p>
      ) : (
        <p>
          Open a ticket from the <Link href={ROUTES.SUPPORT}>Support</Link> page after you sign in.
        </p>
      )}

      {security && (
        <>
          <h2>Report a security issue</h2>
          <p>
            Email <a href={`mailto:${security}`}>{security}</a>. See the{" "}
            <Link href={ROUTES.LEGAL_SECURITY}>Security</Link> page for what to include. We reply within{" "}
            {SECURITY_REPLY_DAYS} working days.
          </p>
        </>
      )}

      {grievance && (
        <>
          <h2>Privacy requests and grievances</h2>
          <p>
            Grievance Officer: {grievance.name}, <a href={`mailto:${grievance.email}`}>{grievance.email}</a>. See
            the <Link href={ROUTES.LEGAL_GRIEVANCE}>Grievance</Link> page for how complaints are handled. We acknowledge within {GRIEVANCE_ACK_HOURS} hours and
            resolve within {GRIEVANCE_RESOLVE_DAYS} days.
          </p>
        </>
      )}

      {dpa && (
        <>
          <h2>Organizations</h2>
          <p>
            Data processing agreements and organization questions: <a href={`mailto:${dpa}`}>{dpa}</a>.
          </p>
        </>
      )}

      <h2>About this project</h2>
      <p>{SERVICE_NOTE}</p>
    </LegalPage>
  );
}
