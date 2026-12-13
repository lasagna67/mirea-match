import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useMemo } from 'react'
import type { PropsWithChildren } from 'react'

import { useDemoSessionStore, useSessionStore } from '@/entities/session'
import type { Role } from '@/entities/session'
import { env } from '@/shared/config/env'

import { ChatContext } from './chat-context'
import { ChatTransport } from './chat-transport'

const demoIds: Record<Role, string> = {
  student: 'd48b72dd-f191-4d2a-abb8-13213955e996',
  teacher: 'd48b72dd-f191-4d2a-abb8-13213955e997',
  admin: 'd48b72dd-f191-4d2a-abb8-13213955e998',
}

export function ChatProvider({ children }: PropsWithChildren) {
  const cache = useQueryClient()
  const transport = useMemo(() => new ChatTransport(cache), [cache])
  const demo = useDemoSessionStore((state) => state.role)
  const account = useSessionStore((state) => state.account)
  const loggingOut = useSessionStore((state) => state.loggingOut)
  const realRoles = { STUDENT: 'student', TEACHER: 'teacher', ADMIN: 'admin' } satisfies Record<
    string,
    Role
  >
  const mockRole = !account && env.enableMocks ? (demo ?? undefined) : undefined
  const role = account ? realRoles[account.role] : mockRole
  const userId = account?.userId ?? (mockRole && demoIds[mockRole])
  useEffect(() => {
    if (!role || !userId || loggingOut) return
    transport.start({ role, userId, mockRole })
    return () => transport.stop()
  }, [transport, role, userId, mockRole, loggingOut])

  return <ChatContext.Provider value={{ transport, role, userId }}>{children}</ChatContext.Provider>
}
