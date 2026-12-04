const CLOSE_CODE_BASE = 4000
const FINAL_CLOSE_MESSAGES: Record<number, string> = {
  429: "Too many terminals are open. Close one and reconnect.",
  403: "This terminal belongs to another account.",
  404: "This lab session no longer exists.",
}

export function finalCloseMessage(code: number): string | null {
  return FINAL_CLOSE_MESSAGES[code - CLOSE_CODE_BASE] ?? null
}

export function isFinalMintStatus(status: number | undefined): boolean {
  return status !== undefined && status >= 400 && status < 500
}
