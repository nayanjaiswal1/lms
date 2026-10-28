// SM-2 grades sent to POST /api/srs/review (see backend internal/srs SM2).
export const SRS_QUALITY = {
  again: 0,
  hard: 1,
  good: 2,
  easy: 3,
} as const;

export type SrsRating = keyof typeof SRS_QUALITY;
