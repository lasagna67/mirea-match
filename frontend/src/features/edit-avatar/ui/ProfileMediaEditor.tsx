import { useState } from 'react'

import type { OwnProfile } from '@/entities/profile'
import type { Role } from '@/entities/session'
import { Button } from '@/shared/ui/button'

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
  const [selected, setSelected] = useState(1)
  const position = Math.min(selected, Math.min(3, (profile.photos?.length ?? 0) + 1))
  const photo = profile.photos?.find((item) => item.position === position)
  const name = [profile.firstName, profile.lastName].filter(Boolean).join(' ')
  return (
    <div className="space-y-5 rounded-card border border-border bg-background p-4 md:p-5">
      <section aria-label="Фотографии" className="space-y-3">
        <h2 className="font-extrabold">Фотографии</h2>
        <div className="grid grid-cols-3 gap-2">
          {profile.photos?.map(({ id, position: slot, url }) => (
            <button
              type="button"
              key={id}
              onClick={() => setSelected(slot)}
              aria-pressed={slot === position}
              className="aspect-square overflow-hidden rounded-button border border-input-border focus-visible:ring-2 focus-visible:ring-primary"
            >
              <img
                src={url}
                alt={legacyAvatar && slot === 1 ? name : `Фото ${slot}`}
                className="size-full object-cover"
              />
            </button>
          ))}
          {(profile.photos?.length ?? 0) < 3 && (
            <Button
              size="sm"
              variant="secondary"
              onClick={() => setSelected((profile.photos?.length ?? 0) + 1)}
            >
              Добавить фото
            </Button>
          )}
        </div>
        <AvatarEditor
          key={position}
          userId={profile.userId}
          name={name}
          avatarUrl={photo?.url}
          target={legacyAvatar && position === 1 ? 'avatar' : position}
          demoRole={demoRole}
          showCurrent={false}
        />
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
