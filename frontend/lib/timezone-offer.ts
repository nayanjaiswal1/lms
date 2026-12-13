const UTC_NAMES = new Set(["UTC", "Etc/UTC", "Etc/GMT", "GMT", "Etc/Universal", "Universal", "Zulu"]);

export function isUtc(timezone: string): boolean {
  return UTC_NAMES.has(timezone);
}

export function shouldOfferDeviceTimezone(saved: string, device: string, dismissed: string): boolean {
  if (!device || !isUtc(saved) || isUtc(device)) return false;
  return dismissed !== device;
}
