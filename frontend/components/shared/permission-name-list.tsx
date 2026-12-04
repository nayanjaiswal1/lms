import { Badge } from "@nayanjaiswal1/kit/ui/badge";

interface PermissionInfo {
  code: string;
  name: string;
  description?: string;
}

interface Props {
  codes: string[];
  catalog: PermissionInfo[];
}

export function PermissionNameList({ codes, catalog }: Props) {
  const byCode = new Map(catalog.map((p) => [p.code, p]));
  const items = codes
    .map((code) => byCode.get(code) ?? { code, name: code, description: undefined })
    .sort((a, b) => a.name.localeCompare(b.name));

  return (
    <div className="flex flex-wrap gap-2">
      {items.map((p) => (
        <Badge key={p.code} title={p.description || undefined} variant="outline">
          {p.name}
        </Badge>
      ))}
    </div>
  );
}
