import { Link } from 'react-router'
import { Pencil } from 'lucide-react'

import { Avatar } from '@/shared/ui/avatar'

import type { Profile } from '../model/types'

type ProfileHeaderProps = {
  profile: Pick<
    Profile,
    'firstName' | 'lastName' | 'photos' | 'institute' | 'course' | 'academicGroup'
  >
  editPath?: string
}

export function ProfileHeader({ profile, editPath = '/profile/edit' }: ProfileHeaderProps) {
  const fullName = `${profile.firstName} ${profile.lastName}`

  const academicInfo = [
    profile.institute,
    profile.course && `${profile.course} курс`,
    profile.academicGroup,
  ]
    .filter(Boolean)
    .join(' · ')

  return (
    <section className="relative isolate grid gap-4 overflow-hidden rounded-card bg-selected p-4 md:max-[1025px]:grid-cols-[auto_minmax(0,1fr)] md:max-[1025px]:items-center md:max-[1025px]:p-5 xl:grid-cols-[auto_1fr_auto] xl:items-center xl:p-7">
      <svg
        viewBox="0 0 400 400"
        fill="none"
        aria-hidden="true"
        className="pointer-events-none absolute -top-32 -right-32 -z-10 size-96 text-primary opacity-10"
      >
        <circle cx="200" cy="200" r="170" stroke="currentColor" />

        <circle cx="200" cy="200" r="120" stroke="currentColor" />

        <ellipse
          cx="200"
          cy="200"
          rx="195"
          ry="70"
          transform="rotate(-35 200 200)"
          stroke="currentColor"
        />
      </svg>

      <Avatar
        name={fullName}
        src={profile.photos[0]}
        size="xl"
        loading="eager"
        className="border-3 border-background"
      />

      <div className="min-w-0 space-y-1 md:max-[1025px]:wrap-anywhere">
        <h2 className="text-2xl font-extrabold break-words text-foreground md:text-3xl">
          {fullName}
        </h2>

        <p className="text-sm text-secondary">{academicInfo}</p>

        <p className="text-xs text-muted">Данные из МИРЭА</p>
      </div>

      <Link
        to={editPath}
        className="flex min-h-11 items-center justify-center gap-2 rounded-button bg-primary px-4 py-3 text-center text-sm font-bold text-on-primary transition-colors hover:bg-accent md:max-[1025px]:col-span-2"
      >
        <Pencil size={16} />
        Редактировать профиль
      </Link>
    </section>
  )
}
