import type { Metadata } from "next";
import Link from "next/link";

import { LegalPage } from "@/components/legal/legal-page";
import { GRIEVANCE_ACK_HOURS, GRIEVANCE_RESOLVE_DAYS, grievanceContact } from "@/lib/legal-constants";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = {
  title: "Grievance Redressal",
  description: "How to raise a grievance or data request with MindForge.",
};

export default function GrievancePage() {
  const officer = grievanceContact();
  return (
    <LegalPage title="Grievance Redressal">
      <p>
        If you have a complaint about MindForge, about content on it, or about how it handles your
        personal data, or a request to access, correct or delete that data, contact our Grievance
        Officer. This page is published under India&apos;s Information Technology (Intermediary
        Guidelines and Digital Media Ethics Code) Rules, 2021 and the Digital Personal Data
        Protection Act, 2023.
      </p>

      <h2>Grievance Officer</h2>
      {officer ? (
        <p>
          {officer.name}
          <br />
          <a href={`mailto:${officer.email}`}>{officer.email}</a>
        </p>
      ) : (
        <p>
          The Grievance Officer&apos;s contact details are not configured on this deployment. Use
          the in-app support ticket system in the meantime.
        </p>
      )}

      <h2>What Happens Next</h2>
      <ul>
        <li>We acknowledge your complaint within {GRIEVANCE_ACK_HOURS} hours.</li>
        <li>We resolve it within {GRIEVANCE_RESOLVE_DAYS} days and tell you what we decided and why.</li>
        <li>
          Reports of intimate images shared without consent, or of impersonation, are handled first.
        </li>
        <li>
          If you are not satisfied with our answer about your personal data, you can complain to the
          Data Protection Board of India.
        </li>
      </ul>

      <h2>Other Ways to Reach Us</h2>
      <ul>
        <li>The in-app support ticket system, from the Support page after you sign in.</li>
        <li>
          Self-service data download and account deletion under Settings → Privacy (see the{" "}
          <Link href={ROUTES.LEGAL_PRIVACY}>Privacy Policy</Link>).
        </li>
      </ul>

      <h2>What to Include</h2>
      <p>
        The email address on your account and a description of the issue or request, so we can
        locate your data. Do not send passwords.
      </p>
    </LegalPage>
  );
}
