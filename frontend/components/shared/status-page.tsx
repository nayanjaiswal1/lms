import { BrandMark } from "@/components/shared/brand-mark";

interface StatusPageProps {
  illustration: React.ReactNode;
  code?: string;
  title: string;
  description: string;
  actions: React.ReactNode;
}

export function StatusPage({ illustration, code, title, description, actions }: StatusPageProps) {
  return (
    <div className="flex-center min-h-[calc(100dvh-var(--header-height)-6rem)] flex-col">
      <div className="card-raised flex w-full max-w-md flex-col items-center gap-3 p-8 text-center">
        <BrandMark className="mb-3" />
        {illustration}
        {code && <p className="text-4xl font-semibold tracking-tight text-primary">{code}</p>}
        <h1 className="text-xl font-semibold tracking-tight">{title}</h1>
        <p className="text-sm text-muted-foreground">{description}</p>
        <div className="mt-3 flex flex-wrap justify-center gap-2">{actions}</div>
      </div>
    </div>
  );
}
