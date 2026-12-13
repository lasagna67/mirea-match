import { Search, Blend, CalendarDays, MessageCircle, UserRound, Flag } from 'lucide-react'

import type { LucideIcon } from 'lucide-react'
import type { Role } from '@/entities/session'

type NavigationItem = {
  id: string
  label: string
  path: string
  icon: LucideIcon
  roles: Role[]
}

export const navigationItems: NavigationItem[] = [
  {
    id: 'search',
    label: 'Поиск',
    path: '/search',
    icon: Search,
    roles: ['student'],
  },
  {
    id: 'matches',
    label: 'Мэтчи',
    path: '/matches',
    icon: Blend,
    roles: ['student'],
  },
  {
    id: 'events',
    label: 'События',
    path: '/events',
    icon: CalendarDays,
    roles: ['student', 'teacher', 'admin'],
  },
  {
    id: 'chats',
    label: 'Чаты',
    path: '/chats',
    icon: MessageCircle,
    roles: ['student', 'teacher', 'admin'],
  },
  {
    id: 'reports',
    label: 'Жалобы',
    path: '/reports',
    icon: Flag,
    roles: ['admin'],
  },
  {
    id: 'profile',
    label: 'Профиль',
    path: '/profile',
    icon: UserRound,
    roles: ['student', 'teacher', 'admin'],
  },
]
