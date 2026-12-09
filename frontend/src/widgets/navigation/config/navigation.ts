import { Search, Link2, CalendarDays, MessageCircle, UserRound, Flag } from 'lucide-react'

import type { LucideIcon } from 'lucide-react'
import type { Role } from '@/entities/session'

type NavigationItem = {
  label: string
  path: string
  icon: LucideIcon
  roles: Role[]
}

export const navigationItems: NavigationItem[] = [
  {
    label: 'Поиск',
    path: '/search',
    icon: Search,
    roles: ['student'],
  },
  {
    label: 'Мэтчи',
    path: '/matches',
    icon: Link2,
    roles: ['student'],
  },
  {
    label: 'События',
    path: '/events',
    icon: CalendarDays,
    roles: ['student', 'teacher', 'admin'],
  },
  {
    label: 'Чаты',
    path: '/chats',
    icon: MessageCircle,
    roles: ['student', 'teacher'],
  },
  {
    label: 'Жалобы',
    path: '/reports',
    icon: Flag,
    roles: ['admin'],
  },
  {
    label: 'Профиль',
    path: '/profile',
    icon: UserRound,
    roles: ['student', 'teacher', 'admin'],
  },
]
