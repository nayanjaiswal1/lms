export const LAB_PROXY_WS_URL = process.env.NEXT_PUBLIC_LAB_PROXY_URL ?? "ws://localhost:18081"

export function buildLabPreviewUrl(token: string, port?: number, path = ""): string {
  const httpUrl = LAB_PROXY_WS_URL.replace(/^ws/, "http")
  const portSegment = port && port > 0 ? `${port}/` : ""
  return `${httpUrl}/preview/${token}/${portSegment}${path}`
}

export const LAB_IDE_PATH_MODE = process.env.NEXT_PUBLIC_LAB_IDE_PATH_MODE === "1"

export function buildLabIdeUrl(sessionId: string, port: number, token: string, path = ""): string {
  const httpUrl = LAB_PROXY_WS_URL.replace(/^ws/, "http")
  return `${httpUrl}/ide/${sessionId}/${port}/${path}?t=${token}`
}
