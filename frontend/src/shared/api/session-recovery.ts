export type RequestSession = {
  signal: AbortSignal
  revision: number
}

type SessionRecovery = {
  current: () => RequestSession | undefined
  recover: (request: RequestSession) => Promise<boolean>
}

export let sessionRecovery: SessionRecovery | undefined

export function registerSessionRecovery(recovery: SessionRecovery) {
  sessionRecovery = recovery

  return () => {
    if (sessionRecovery === recovery) {
      sessionRecovery = undefined
    }
  }
}
