import type { ReactNode } from "react";

import { LEGAL_PAGES_LAST_UPDATED } from "@/lib/legal-constants";

interface LegalPageProps {
  title: string;
  children: ReactNode;
  description?: string;
}

export function LegalPage({ title, children, description }: LegalPageProps) {
  return (
    <div className="page-container-sm py-6">
      <h1 className="page-title">{title}</h1>
      <p className="page-description">{description ?? `Last updated: ${LEGAL_PAGES_LAST_UPDATED}`}</p>
      <div className="prose-content mt-8">{children}</div>
    </div>
  );
}
