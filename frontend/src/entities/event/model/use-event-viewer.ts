import { useDemoSessionStore, useSessionStore } from '@/entities/session'

export function useEventViewer(real: boolean) {
  const account = useSessionStore((state) => state.account)
  const demoRole = useDemoSessionStore((state) => state.role)
  const activeAccount = real ? account : null

  return {
    accountId: activeAccount?.userId,
    demoRole: real ? undefined : (demoRole ?? undefined),
    canManage: real
      ? Boolean(activeAccount?.roles.some((role) => role === 'TEACHER' || role === 'ADMIN'))
      : demoRole === 'admin',
    canJoin: real ? Boolean(activeAccount) : demoRole === 'student',
  }
}
