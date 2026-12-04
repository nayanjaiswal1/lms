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
  staleNamed: (name: string) => `This browser is now signed in as ${name}. Reload to continue.`,
  menuLabel: "Switch account",
  current: "Signed in",
  switchTo: "Switch to this account",
  signOutOne: "Sign out of this account",
  signOutAll: "Sign out of all accounts",
  add: "Add account",
  manage: "Manage",
  manageTitle: "Manage accounts",
  manageDescription: "Switch, add or sign out of the accounts linked to this browser.",
  switchAction: "Switch",
  remove: "Remove",
  signOut: "Sign out",
  signingOut: "Signing out…",
  limit: (max: number) => `Limit of ${max} accounts reached`,
  switching: (name: string) => `Switching to ${name}…`,
  addTitle: "Add an account",
  addDescription: "Sign in with another account. You can switch between them from the user menu.",
  addSignedInAs: (name: string) => `You are signed in as ${name}.`,
  addCancelPrompt: "Changed your mind?",
  addCancel: "Back to MindForge",
} as const;

export const MAX_DEVICE_ACCOUNTS = 5;

export const ADD_ACCOUNT_PARAM = "add";

export const ACCOUNT_MISMATCH_MESSAGE = "You switched accounts in another tab. Reload this page.";
