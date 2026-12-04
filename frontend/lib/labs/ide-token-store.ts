import { mintWSTokenAction } from "@/app/(app)/labs/[labId]/actions"

const IDE_TOKEN_REFRESH_MS = 4 * 60 * 1000

export interface IdeTokens {
  first: string | null
  latest: string | null
  failed: boolean
}

interface IdeTokenStore {
  subscribe: (listener: () => void) => () => void
  getSnapshot: () => IdeTokens
  mintNow: () => Promise<string | null>
}

const INITIAL: IdeTokens = { first: null, latest: null, failed: false }

export function createIdeTokenStore(sessionId: string): IdeTokenStore {
  let state = INITIAL
  let timer: ReturnType<typeof setInterval> | null = null
  const listeners = new Set<() => void>()

  const set = (next: IdeTokens) => {
    state = next
    listeners.forEach((l) => l())
  }

  const mint = async (): Promise<string | null> => {
    const res = await mintWSTokenAction(sessionId)
    if (!res.ok || !res.data) {
      if (state.latest === null) set({ ...state, failed: true })
      return null
    }
    const token = res.data.session_token
    set({ first: state.first ?? token, latest: token, failed: false })
    return token
  }

  return {
    subscribe(listener) {
      listeners.add(listener)
      if (timer === null) {
        void mint()
        timer = setInterval(() => void mint(), IDE_TOKEN_REFRESH_MS)
      }
      return () => {
        listeners.delete(listener)
        if (listeners.size === 0 && timer !== null) {
          clearInterval(timer)
          timer = null
        }
      }
    },
    getSnapshot: () => state,
    mintNow: mint,
  }
}
