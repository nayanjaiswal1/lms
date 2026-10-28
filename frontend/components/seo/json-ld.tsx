interface JsonLdProps {
  data: Record<string, unknown>;
}

// Structured data for crawlers. "\\u003c" is escaped so a title like "</script>" cannot close the tag.
export function JsonLd({ data }: JsonLdProps) {
  return <script dangerouslySetInnerHTML={{ __html: JSON.stringify(data).replace(/</g, "\u003c") }} type="application/ld+json" />;
}
