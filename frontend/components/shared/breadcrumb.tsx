import Link from "next/link";

export interface BreadcrumbItem {
  label: string;
  href?: string;
  hint?: string;
}

interface BreadcrumbProps {
  items: BreadcrumbItem[];
}

export function Breadcrumb({ items }: BreadcrumbProps) {
  return (
    <nav aria-label="Breadcrumb" className="mb-4 flex flex-wrap items-center gap-1 text-sm lg:hidden text-muted-foreground">
      {items.map((item, i) => (
        <span className="flex items-center gap-1" key={item.label}>
          {i > 0 && <span aria-hidden>/</span>}
          {item.href ? (
            <Link className="hover:text-foreground" href={item.href}>
              {item.label}
            </Link>
          ) : (
            <span aria-current="page" className="text-foreground">{item.label}</span>
          )}
          {item.hint && <span className="text-xs">({item.hint})</span>}
        </span>
      ))}
    </nav>
  );
}
