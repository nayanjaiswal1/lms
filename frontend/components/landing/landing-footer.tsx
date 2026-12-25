import Link from "next/link";

import { LanguageSelect } from "@/components/preferences/language-select";
import { BrandMark } from "@/components/shared/brand-mark";
import { SERVICE_NOTE } from "@/lib/legal-constants";
import ROUTES from "@/lib/routes";
import { getI18n } from "@/lib/server/i18n";

interface FooterColumn {
  title: string;
  links: readonly { label: string; href: string }[];
}

const FOOTER_COLUMNS: readonly FooterColumn[] = [
  {
    title: "Product",
    links: [
      { label: "Log in", href: ROUTES.LOGIN },
      { label: "Start free", href: ROUTES.REGISTER },
      { label: "For organizations", href: ROUTES.ORG_LANDING },
    ],
  },
  {
    title: "Legal",
    links: [
      { label: "Privacy", href: ROUTES.LEGAL_PRIVACY },
      { label: "Terms", href: ROUTES.LEGAL_TERMS },
      { label: "Refunds", href: ROUTES.LEGAL_REFUND_POLICY },
      { label: "Cookies", href: ROUTES.LEGAL_COOKIES },
      { label: "Acceptable use", href: ROUTES.LEGAL_ACCEPTABLE_USE },
    ],
  },
  {
    title: "Trust",
    links: [
      { label: "Contact", href: ROUTES.CONTACT },
      { label: "Security", href: ROUTES.LEGAL_SECURITY },
      { label: "Data processing", href: ROUTES.LEGAL_DPA },
      { label: "Grievance", href: ROUTES.LEGAL_GRIEVANCE },
    ],
  },
];

export async function LandingFooter() {
  const { t, text } = await getI18n();
  return (
    <footer className="border-t border-border bg-muted/40">
      <div className="page-container py-8">
        <div className="grid gap-8 md:grid-cols-[1.2fr_3fr]">
          <div className="flex flex-col items-start gap-3">
            <BrandMark iconClassName="h-7 w-7" />
            <p className="max-w-xs text-sm text-muted-foreground">{t("Learn it. Build it. Keep it.")}</p>
          </div>

          <nav aria-label={t("Footer")} className="grid gap-x-6 gap-y-8 md:grid-cols-3">
            {FOOTER_COLUMNS.map(({ title, links }) => (
              <div key={title}>
                <h2 className="text-xs font-semibold uppercase tracking-widest text-foreground">{text(title)}</h2>
                <ul className="mt-3 flex flex-col">
                  {links.map(({ label, href }) => (
                    <li key={label}>
                      <Link
                        className="flex min-h-11 items-center text-sm text-muted-foreground transition-colors duration-fast hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring md:min-h-8"
                        href={href}
                      >
                        {text(label)}
                      </Link>
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </nav>
        </div>

        <div className="mt-10 flex flex-col gap-2 border-t border-border pt-6 text-xs text-muted-foreground">
          <p className="max-w-3xl">{text(SERVICE_NOTE)}</p>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p>© MindForge</p>
            <LanguageSelect />
          </div>
        </div>
      </div>
    </footer>
  );
}
