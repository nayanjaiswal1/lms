import { BrandMark } from "@/components/shared/brand-mark";

interface StatusPageProps {
  illustration: React.ReactNode;
  code?: string;
  title: string;
  description: string;
  actions: React.ReactNode;
  /** Show the logo: only for pages rendered outside the app shell (no header). */
  brand?: boolean;
}

/** Error and not-found states: a quiet centred block inside the app shell (the header already shows the brand). */
export function StatusPage({ illustration, code, title, description, actions, brand }: StatusPageProps) {
  return (
    <div className="flex-center min-h-[calc(100dvh-var(--header-height)-6rem)] flex-col px-4">
      <div className="flex w-full max-w-sm flex-col items-center gap-2 text-center">
        {brand && <BrandMark className="mb-4" />}
        <div className="mb-2 [&_svg]:max-w-40">{illustration}</div>
        {code && <p className="text-4xl font-semibold tracking-tight text-primary">{code}</p>}
        <h1 className="text-balance text-xl font-semibold tracking-tight">{title}</h1>
        <p className="text-pretty text-sm text-muted-foreground">{description}</p>
        <div className="mt-4 flex w-full flex-col gap-2 sm:w-auto sm:flex-row sm:justify-center [&>*]:w-full sm:[&>*]:w-auto">{actions}</div>
      </div>
    </div>
  );
}
