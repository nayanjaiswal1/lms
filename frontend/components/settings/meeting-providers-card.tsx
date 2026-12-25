import { MeetingProviderRow } from "@/components/settings/meeting-provider-row";
import type { MeetingProvider } from "@/lib/meetings";

const CALLBACK_MESSAGES: Record<string, string> = {
  connected: "Connected. New sessions booked without a link now get one automatically.",
  denied: "Access was not granted, so nothing was connected.",
  no_access: "The account did not grant everything that is needed to create meetings. Try again and accept every permission.",
  invalid: "The connect request expired. Start again.",
  sign_in: "Your sign-in ended while connecting. Start again.",
  failed: "The provider could not be connected. Try again in a few minutes.",
};

interface MeetingProvidersCardProps {
  providers: MeetingProvider[] | null;
  result?: string;
}

export function MeetingProvidersCard({ providers, result }: MeetingProvidersCardProps) {
  const message = result ? CALLBACK_MESSAGES[result] : undefined;
  const usesManualLinks = providers?.every((p) => !p.is_default);

  return (
    <section aria-labelledby="meeting-providers-heading" className="card-base space-y-4 p-6">
      <div>
        <h2 className="subsection-title text-foreground" id="meeting-providers-heading">Meeting links</h2>
        <p className="mt-1 text-sm text-muted-foreground">
          Connect the account that hosts your mentor sessions. Every booking without a link of its own then gets a room,
          and the room follows when the session is moved or cancelled.
        </p>
      </div>
      {message && <output className="block text-sm text-foreground">{message}</output>}
      {!providers && <p className="text-sm text-destructive">Meeting providers could not be loaded. Reload the page to try again.</p>}
      {providers?.length === 0 && (
        <p className="text-sm text-muted-foreground">
          Google Meet and Zoom are not set up on this server. Mentors can still add their own meeting links.
        </p>
      )}
      {providers && providers.length > 0 && (
        <>
          <ul className="divide-y divide-border">
            {providers.map((provider) => <MeetingProviderRow key={provider.provider} provider={provider} />)}
          </ul>
          {usesManualLinks && (
            <p className="text-sm text-muted-foreground">New sessions use manual links until you pick a provider.</p>
          )}
        </>
      )}
    </section>
  );
}
