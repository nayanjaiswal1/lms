export const en = ["Language", "Couldn't save your language.", "That language is not available."] as const
export type MessageKey = (typeof en)[number]
