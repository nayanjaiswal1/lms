import type { Metadata } from "next";

import { LegalPage } from "@/components/legal/legal-page";

export const metadata: Metadata = {
  title: "Cookie Policy",
  description: "The cookies MindForge sets and why.",
};

export default function CookiesPage() {
  return (
    <LegalPage title="Cookie Policy">
      <p>
        MindForge sets only the cookies needed to sign you in, protect your session and remember
        your language. We do not set advertising cookies.
      </p>

      <h2>Cookies We Set</h2>
      <ul>
        <li>
          <strong>access_token</strong>: short-lived sign-in token. HttpOnly, SameSite=Lax. Expires
          when the access token does.
        </li>
        <li>
          <strong>refresh_token</strong>: lets us renew your session without asking you to sign in
          again. HttpOnly, SameSite=Lax. Valid for the refresh-token lifetime.
        </li>
        <li>
          <strong>csrf_token</strong>: readable by the page so it can be sent back with
          state-changing requests, protecting against cross-site request forgery. SameSite=Lax.
        </li>
        <li>
          <strong>device_id</strong>: a random identifier that lets this browser keep several
          accounts signed in and switch between them. It holds no credential and we store only a
          hash of it. HttpOnly, SameSite=Lax. Lasts about 400 days; removed when you sign out of
          all accounts.
        </li>
        <li>
          <strong>locale</strong>: the language you chose for the interface, so pages open in it
          before you sign in. SameSite=Lax. Lasts 1 year.
        </li>
      </ul>

      <h2>Local Storage</h2>
      <p>
        The app may keep interface preferences and unsent drafts in your browser&apos;s local
        storage. These stay on your device.
      </p>
      <p>
        On public learning paths you can use without signing in, we also store your progress and a
        random anonymous visitor ID in local storage. The ID is not linked to your name, email or IP
        address. It lets us count visitors and learners per path without identifying anyone. To
        opt out, turn on Global Privacy Control or Do Not Track in your browser: we then create no
        visitor ID and do not count your visit. Your progress is still kept on your device. Clearing
        your browser data removes both; a progress link or an account keeps your progress safe.
      </p>

      <h2>Controlling Cookies</h2>
      <p>
        You can block or delete cookies in your browser settings, but you will not be able to stay
        signed in without the cookies above. Signing out clears them.
      </p>
    </LegalPage>
  );
}
