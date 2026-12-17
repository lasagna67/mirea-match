import { useDemoSessionStore, useSessionStore } from '@/entities/session'

export function useEventViewer(real: boolean) {
  const account = useSessionStore((state) => state.account)
  const demoRole = useDemoSessionStore((state) => state.role)
  const activeAccount = real ? account : null

  return {
    accountId: activeAccount?.userId,
    demoRole: real ? undefined : (demoRole ?? undefined),
    isTeacher: real ? activeAccount?.role === 'TEACHER' : demoRole === 'teacher',
    canManage: real
      ? activeAccount?.role === 'TEACHER' || activeAccount?.role === 'ADMIN'
      : demoRole === 'admin' || demoRole === 'teacher',
    canJoin: real ? activeAccount?.role === 'STUDENT' : demoRole === 'student',
  }
}
