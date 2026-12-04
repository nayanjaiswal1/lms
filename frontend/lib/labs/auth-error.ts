export function isLabAuthError(res: { status?: number }): boolean {
  return res.status === 401
}
