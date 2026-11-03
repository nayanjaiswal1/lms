/** One signed-in account linked to this browser (GET /api/auth/accounts). */
export interface DeviceAccount {
  id: string;
  name: string;
  email: string;
  avatar_url: string | null;
  current: boolean;
}

export interface DeviceAccountList {
  accounts: DeviceAccount[];
  can_add: boolean;
}

export const ACCOUNT_COPY = {
  switchFailed: "Could not switch accounts. Please try again.",
  removeFailed: "Could not remove the account. Please try again.",
  loadFailed: "Could not load your accounts.",
  staleTitle: "You switched accounts",
  staleBody: "This browser is now signed in as a different account. Reload to continue.",
  staleAction: "Reload",
} as const;

/** Query flag on /login and the OAuth start URLs: add an account instead of redirecting a signed-in user away. */
export const ADD_ACCOUNT_PARAM = "add";

/** Body of the backend's 409 when X-Account-Id no longer matches the session (middleware.AccountMismatchMessage). */
export const ACCOUNT_MISMATCH_MESSAGE = "You switched accounts in another tab. Reload this page.";
