export function containerHours(seconds: number): string {
  return (Math.max(0, seconds) / 3600).toFixed(1);
}

export function minutesMatchingTotal(rowSeconds: number[], totalSeconds: number): number[] {
  const exact = rowSeconds.map((s) => Math.max(0, s) / 60);
  const minutes = exact.map(Math.floor);
  const spare = Math.round(Math.max(0, totalSeconds) / 60) - minutes.reduce((a, b) => a + b, 0);
  exact
    .map((m, i) => ({ i, frac: m - Math.floor(m) }))
    .sort((a, b) => b.frac - a.frac)
    .slice(0, Math.max(0, spare))
    .forEach(({ i }) => {
      minutes[i] += 1;
    });
  return minutes;
}
