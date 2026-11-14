interface JsonLdProps {
  data: Record<string, unknown>;
}

// "<" becomes backslash + "u003c" (still valid JSON) so a title like "</script>" cannot close the tag.
const LT_ESCAPE = `${String.fromCharCode(0x5c)}u003c`;

export function JsonLd({ data }: JsonLdProps) {
  return <script dangerouslySetInnerHTML={{ __html: JSON.stringify(data).replaceAll("<", LT_ESCAPE) }} type="application/ld+json" />;
}
