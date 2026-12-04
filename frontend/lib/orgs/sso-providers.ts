export const SSO_PROVIDERS: { value: string; label: string; available?: false }[] = [
  { value: "google",   label: "Google Workspace" },
  { value: "azure_ad", label: "Microsoft Azure AD" },
  { value: "okta",     label: "Okta" },
  { value: "saml",     label: "SAML 2.0", available: false },
  { value: "oidc",     label: "OpenID Connect" },
];

export function ssoProviderLabel(value: string): string {
  return SSO_PROVIDERS.find((p) => p.value === value)?.label ?? value;
}
