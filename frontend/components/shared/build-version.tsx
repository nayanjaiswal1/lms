const VERSION = process.env.NEXT_PUBLIC_APP_VERSION;

export function BuildVersion() {
  if (!VERSION) return null;
  return (
    <p className="mt-10 select-all truncate text-xs text-muted-foreground">
      Build {VERSION}
    </p>
  );
}
