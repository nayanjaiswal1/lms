import { describe, expect, it } from "vite-plus/test"
import { finalCloseMessage, isFinalMintStatus } from "./terminal-retry"

describe("finalCloseMessage", () => {
  it("is final for refusals the proxy will repeat", () => {
    for (const code of [4429, 4403, 4404]) expect(finalCloseMessage(code)).not.toBeNull()
  })
  it("retries transient proxy failures and plain disconnects", () => {
    for (const code of [4502, 4503, 1001, 1006]) expect(finalCloseMessage(code)).toBeNull()
  })
})

describe("isFinalMintStatus", () => {
  it("gives up on 4xx, retries 5xx and network errors", () => {
    expect(isFinalMintStatus(429)).toBe(true)
    expect(isFinalMintStatus(500)).toBe(false)
    expect(isFinalMintStatus(undefined)).toBe(false)
  })
})
