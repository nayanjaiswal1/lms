export const SRS_QUALITY = {
  again: 0,
  hard: 1,
  good: 2,
  easy: 3,
} as const;

export type SrsRating = keyof typeof SRS_QUALITY;
