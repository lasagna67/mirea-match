import { create } from 'zustand'
import { createJSONStorage, persist } from 'zustand/middleware'

import type { Role } from './types'

type DemoSessionState = {
  role: Role | null

  login: (role: Role) => void
  logout: () => void
}

export const useDemoSessionStore = create<DemoSessionState>()(
  persist(
    (set) => ({
      role: null,

      login: (role) => set({ role }),
      logout: () => set({ role: null }),
    }),
    {
      name: 'matcher-demo-session',
      storage: createJSONStorage(() => sessionStorage),
      partialize: (state) => ({
        role: state.role,
      }),
    },
  ),
)

export function getDemoHomePath(role: Role) {
  return role === 'student' ? '/search' : '/events'
}
