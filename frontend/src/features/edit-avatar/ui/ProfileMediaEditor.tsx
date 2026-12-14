import type { OwnProfile } from '@/entities/profile'
import type { Role } from '@/entities/session'

import { AvatarEditor } from './AvatarEditor'

export function ProfileMediaEditor({
  profile,
  demoRole,
  legacyAvatar = false,
}: {
  profile: OwnProfile
  demoRole?: Role
  legacyAvatar?: boolean
}) {
  const photos = [...(profile.photos ?? [])].sort((a, b) => a.position - b.position).slice(0, 3)
  const freePosition = [1, 2, 3].find(
    (position) => !photos.some((photo) => photo.position === position),
  )
  const name = [profile.firstName, profile.lastName].filter(Boolean).join(' ')
  return (
    <div className="space-y-5 rounded-card border border-border bg-background p-4 md:p-5">
      <section aria-label="Фотографии" className="space-y-3">
        <h2 className="font-extrabold">Фотографии</h2>
        <div className="grid grid-cols-3 gap-2">
          {photos.map(({ position, url }) => (
            <AvatarEditor
              key={position}
              userId={profile.userId}
              name={position === 1 ? name : `Фото ${position}`}
              avatarUrl={url}
              target={legacyAvatar && position === 1 ? 'avatar' : position}
              demoRole={demoRole}
            />
          ))}
          {photos.length < 3 && freePosition !== undefined && (
            <AvatarEditor
              key={freePosition}
              userId={profile.userId}
              name={name}
              target={legacyAvatar && freePosition === 1 ? 'avatar' : freePosition}
              demoRole={demoRole}
            />
          )}
        </div>
      </section>
      <AvatarEditor
        userId={profile.userId}
        name={name}
        avatarUrl={profile.resumeUrl}
        target="resume"
        demoRole={demoRole}
        showCurrent={false}
      />
    </div>
  )
}
