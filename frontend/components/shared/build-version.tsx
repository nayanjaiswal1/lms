const VERSION = process.env.NEXT_PUBLIC_APP_VERSION;

export function BuildVersion() {
  if (!VERSION) return null;
  const release = VERSION.replace(/^v/, "").split(/[-+]/)[0];
  return (
    <p className="mt-10 truncate text-xs text-muted-foreground" title={VERSION}>
      Version {release}
    </p>
  );
}
