// The build this page was served from, e.g. v0.2.0-dev.57+75cebb14. Baked in at image build time
// (NEXT_PUBLIC_APP_VERSION); absent in local dev, where there is no build to name.
const VERSION = process.env.NEXT_PUBLIC_APP_VERSION;

export function BuildVersion() {
  if (!VERSION) return null;
  return (
    <p className="mt-10 select-all truncate text-xs text-muted-foreground">
      Build {VERSION}
    </p>
  );
}
