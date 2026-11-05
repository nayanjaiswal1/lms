import { absoluteUrl, SITE_DESCRIPTION, SITE_NAME } from "@/lib/site";
import ROUTES from "@/lib/routes";

// llms.txt (llmstxt.org): a plain-markdown map of the public site for AI assistants and their crawlers.
const LINKS: ReadonlyArray<readonly [string, string, string]> = [
  ["Home", ROUTES.HOME, "What the platform offers and pricing"],
  ["Learning paths", ROUTES.PATHS, "Public learning paths and problem lists"],
  ["Live demo", ROUTES.DEMO, "Explore with sample data, no account"],
  ["For organisations", ROUTES.ORG_LANDING, "Run a training program on your own tenant"],
  ["Contact", ROUTES.CONTACT, "Support, security and privacy contacts"],
  ["Privacy policy", ROUTES.LEGAL_PRIVACY, "How personal data is handled"],
  ["Terms", ROUTES.LEGAL_TERMS, "Terms of service"],
];

export function GET() {
  const body = [
    `# ${SITE_NAME}`,
    "",
    `> ${SITE_DESCRIPTION}`,
    "",
    "## Public pages",
    ...LINKS.map(([title, path, note]) => `- [${title}](${absoluteUrl(path)}): ${note}`),
    "",
    `Sitemap: ${absoluteUrl("/sitemap.xml")}`,
    "",
  ].join("\n");
  return new Response(body, { headers: { "Content-Type": "text/markdown; charset=utf-8", "Cache-Control": "public, max-age=3600" } });
}
