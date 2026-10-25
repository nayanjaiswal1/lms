import { BrandMark } from "@/components/shared/brand-mark";

interface StatusPageProps {
  /** Illustration from `status-illustrations.tsx`. */
  illustration: React.ReactNode;
  /** Large muted label above the title, e.g. "404". */
  code?: string;
  title: string;
  description: string;
  actions: React.ReactNode;
}

// One centred card for every "nothing to show" state (404, route errors) so
// they match the rest of the app instead of a bare line of text.
export function StatusPage({ illustration, code, title, description, actions }: StatusPageProps) {
  return (
    // Viewport minus the shell's header and content padding (~6rem): centres in the content area without making the page scroll. Outside the shell it is just a little short of full height.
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
