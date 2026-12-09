import { NavLink } from 'react-router'

import type { Role } from '@/entities/session'

import { navigationItems } from '../config/navigation'

type NavigationProps = {
  role: Role
}

export function Navigation({ role }: NavigationProps) {
  const items = navigationItems.filter((item) => item.roles.includes(role))

  return (
    <nav
      aria-label="Основная навигация"
      className="flex border-t border-border bg-background pb-[env(safe-area-inset-bottom)] md:w-60 md:flex-col md:border-t-0 md:border-r md:p-4"
    >
      {items.map(({ label, path, icon: Icon }) => (
        <NavLink
          key={path}
          to={path}
          className={({ isActive }) =>
            `flex flex-1 flex-col items-center justify-center gap-1 px-2 py-3 text-xs md:flex-none md:flex-row md:justify-start md:gap-3 md:rounded-button md:text-sm ${
              isActive ? 'bg-selected text-blue-700' : 'text-muted'
            }`
          }
        >
          <Icon size={22} />
          <span>{label}</span>
        </NavLink>
      ))}
    </nav>
  )
}
