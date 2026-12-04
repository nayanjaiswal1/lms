interface JsonLdProps {
  data: Record<string, unknown>;
}

const LT_ESCAPE = `${String.fromCharCode(0x5c)}u003c`;

export function JsonLd({ data }: JsonLdProps) {
  return <script dangerouslySetInnerHTML={{ __html: JSON.stringify(data).replaceAll("<", LT_ESCAPE) }} type="application/ld+json" />;
}
