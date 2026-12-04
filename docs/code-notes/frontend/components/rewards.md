# frontend/components/rewards

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## leaderboard-table.tsx

### `myProgressPct?: number;`

Progress (0-100) toward the next level — shown inline under your own row instead of a separate widget.

### `myAchievements?: UserAchievement[];`

Shown inline under your own row instead of a separate widget.

### `if (rank >= 1 && rank <= 3) {`

Top-3 share the primary tint — rank stays a real number (not an emoji)
so it reads consistently across platforms and screen readers.

## reward-result-notifier.tsx

### `const t = setTimeout(() => showRewardToasts(result), 600);`

Slight delay so the page renders first.
