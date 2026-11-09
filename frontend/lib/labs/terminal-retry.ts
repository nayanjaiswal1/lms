// Retry policy for the lab terminal WebSocket (hooks/use-lab-terminal.ts).
// labproxy refuses a connect after the upgrade with close code 4000 + the HTTP
// status it would have answered (cmd/labproxy closeCodeBase). Codes listed here
// are final: retrying with a fresh token cannot change the outcome.
const CLOSE_CODE_BASE = 4000
const FINAL_CLOSE_MESSAGES: Record<number, string> = {
  429: "Too many terminals are open. Close one and reconnect.",
  403: "This terminal belongs to another account.",
  404: "This lab session no longer exists.",
}

/** Message to show when `code` is a final close, or null when retrying is worthwhile. */
export function finalCloseMessage(code: number): string | null {
  return FINAL_CLOSE_MESSAGES[code - CLOSE_CODE_BASE] ?? null
}

/** A 4xx from minting the token is a refusal (limit, no access); network/5xx is transient. */
export function isFinalMintStatus(status: number | undefined): boolean {
  return status !== undefined && status >= 400 && status < 500
}
