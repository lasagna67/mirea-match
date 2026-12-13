import type { ReactNode } from 'react'

import { useQuery } from '@tanstack/react-query'
import { Settings } from 'lucide-react'
import { Link } from 'react-router'

import { ProfileHeader, profileQueries, useOwnProfile } from '@/entities/profile'

import { useDemoSessionStore } from '@/entities/session'

import { Badge } from '@/shared/ui/badge'
import { Button } from '@/shared/ui/button'
import { PageHeader } from '@/shared/ui/page-header'

function ProfileSection({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="space-y-3 border-b border-border py-4 last:border-b-0 md:max-[1025px]:first:pt-0 md:max-[1025px]:last:pb-0">
      <h2 className="text-base font-extrabold text-foreground lg:text-section">{title}</h2>

      {children}
    </section>
  )
}

function ProfileTags({ tags }: { tags: string[] }) {
  if (!tags.length) {
    return <p className="text-sm text-muted">Пока ничего не добавлено</p>
  }

  return (
    <div className="flex flex-wrap gap-2">
      {tags.map((tag) => (
        <Badge key={tag}>{tag}</Badge>
      ))}
    </div>
  )
}

export function ProfilePage() {
  const role = useDemoSessionStore((state) => state.role)

  const { data: ownProfile } = useOwnProfile(role)

  const { data: profile, isPending, isError, error, refetch } = useQuery(profileQueries.own(role))

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title="Мой профиль"
        className="mx-auto w-full max-w-content md:bg-transparent md:px-8 md:py-6 md:max-[1025px]:px-6"
        action={
          <Link
            to="/profile/settings"
            aria-label="Настройки"
            className="grid size-11 place-items-center rounded-full border border-border bg-background"
          >
            <Settings size={20} />
          </Link>
        }
      />

      <div className="mx-auto w-full max-w-content space-y-4 px-4 pb-8 md:px-8 md:max-[1025px]:px-6">
        {isPending ? (
          <div role="status" aria-label="Загрузка профиля" className="space-y-4">
            <div className="h-48 animate-pulse rounded-card bg-tag" />
            <div className="h-32 animate-pulse rounded-card bg-tag" />
            <div className="h-24 animate-pulse rounded-card bg-tag" />
          </div>
        ) : isError ? (
          <div className="space-y-4 rounded-card border border-border p-5">
            <p className="text-error">{error.message}</p>

            <Button onClick={() => void refetch()}>Повторить</Button>
          </div>
        ) : (
          <>
            <ProfileHeader profile={profile} />

            <div className="grid gap-4 md:max-[1025px]:grid-cols-1 lg:grid-cols-[1.2fr_1fr] lg:items-start">
              <div className="bg-background md:max-[1025px]:min-w-0 md:max-[1025px]:rounded-card md:max-[1025px]:border md:max-[1025px]:border-border md:max-[1025px]:p-5 md:max-[1025px]:wrap-anywhere lg:rounded-card lg:border lg:border-border lg:px-5">
                <ProfileSection title="О себе">
                  <p className="text-sm leading-relaxed whitespace-pre-wrap text-secondary">
                    {profile.bio || 'Описание не добавлено'}
                  </p>
                </ProfileSection>

                <ProfileSection title="Интересы">
                  <ProfileTags tags={profile.interests} />
                </ProfileSection>

                <ProfileSection title="Hard skills">
                  <ProfileTags tags={profile.skills} />
                </ProfileSection>

                <ProfileSection title="Цели">
                  <ProfileTags tags={profile.goals} />
                </ProfileSection>
              </div>

              <div className="bg-background md:max-[1025px]:min-w-0 md:max-[1025px]:rounded-card md:max-[1025px]:border md:max-[1025px]:border-border md:max-[1025px]:p-5 md:max-[1025px]:wrap-anywhere lg:rounded-card lg:border lg:border-border lg:px-5">
                {profile.photos.length > 0 && (
                  <ProfileSection title="Фотографии">
                    <div className="grid grid-cols-3 gap-2">
                      {profile.photos.map((photo, index) => (
                        <img
                          key={index}
                          src={photo}
                          alt={`Фотография ${index + 1}`}
                          loading="lazy"
                          decoding="async"
                          className="aspect-square w-full rounded-button object-cover"
                        />
                      ))}
                    </div>
                  </ProfileSection>
                )}

                <ProfileSection title="Контакты">
                  <div className="space-y-2 text-sm text-secondary">
                    <p>Telegram: {profile.telegram || 'Не указан'}</p>

                    <p className="break-all">Портфолио: {profile.github || 'Не указано'}</p>
                    {ownProfile?.resumeUrl && (
                      <a
                        className="text-primary underline"
                        href={ownProfile.resumeUrl}
                        target="_blank"
                        rel="noreferrer"
                      >
                        Открыть резюме
                      </a>
                    )}
                  </div>
                </ProfileSection>

                <ProfileSection title="Мои мероприятия">
                  <p className="text-sm text-muted">
                    Здесь будут мероприятия, в которых вы участвуете.
                  </p>

                  <Link to="/events" className="inline-block text-sm font-bold text-primary">
                    Найти мероприятия
                  </Link>
                </ProfileSection>
              </div>
            </div>
          </>
        )}
      </div>
    </section>
  )
}
