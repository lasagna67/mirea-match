import { Link } from 'react-router'
import { Settings } from 'lucide-react'

import { useCatalogTitles } from '@/entities/catalog'
import type { CatalogKind, TagType } from '@/entities/catalog'
import { ProfileHeader, useOwnProfile } from '@/entities/profile'
import { useSessionStore } from '@/entities/session'
import { Badge } from '@/shared/ui/badge'
import { Button } from '@/shared/ui/button'
import { PageHeader } from '@/shared/ui/page-header'

import { ProfileSection } from './profile-sections'

function ProfileTerms({
  title,
  kind,
  userId,
  ids,
  type,
}: {
  title: string
  kind: CatalogKind
  userId: string
  ids: string[]
  type?: TagType
}) {
  const terms = useCatalogTitles(userId, kind, ids)
  const visibleIds =
    type && terms.data
      ? ids.filter((id) =>
          terms.data?.some((term) => term.id === id && 'type' in term && term.type === type),
        )
      : ids
  const lookup = new Map(terms.data?.map(({ id, title }) => [id, title]))
  return (
    <ProfileSection title={title}>
      {!visibleIds.length && <p className="text-sm text-muted">Пока ничего не добавлено</p>}
      {ids.length > 0 && terms.isPending && (
        <p role="status" className="text-sm">
          Загрузка названий…
        </p>
      )}
      {terms.isError && (
        <div className="space-y-2">
          <p role="alert" className="text-sm text-error">
            Не удалось загрузить названия.
          </p>
          <Button size="sm" variant="secondary" onClick={() => void terms.refetch()}>
            Повторить
          </Button>
        </div>
      )}
      <div className="flex flex-wrap gap-2">
        {terms.data &&
          visibleIds.map((id) => <Badge key={id}>{lookup.get(id) ?? 'Значение недоступно'}</Badge>)}
      </div>
    </ProfileSection>
  )
}

export function OwnProfilePage() {
  const account = useSessionStore((state) => state.account)
  const query = useOwnProfile()
  const profile = query.data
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
        {query.isPending && <p role="status">Загрузка профиля…</p>}
        {query.isError && (
          <div className="space-y-3">
            <p role="alert" className="text-error">
              {query.error.message}
            </p>
            <Button onClick={() => void query.refetch()}>Повторить</Button>
          </div>
        )}
        {account && profile && (
          <>
            <ProfileHeader
              profile={{
                firstName: profile.firstName ?? '',
                lastName: profile.lastName ?? '',
                photos: profile.photos.map(({ url }) => url),
                institute: profile.institute ?? '',
                course: profile.course ?? null,
                academicGroup: profile.academicGroup ?? null,
              }}
              editPath={profile.state === 'INCOMPLETE' ? '/onboarding' : '/profile/edit'}
            />
            <div className="grid gap-4 md:max-[1025px]:grid-cols-1 lg:grid-cols-[1.2fr_1fr] lg:items-start">
              <div className="bg-background md:max-[1025px]:min-w-0 md:max-[1025px]:rounded-card md:max-[1025px]:border md:max-[1025px]:border-border md:max-[1025px]:p-5 md:max-[1025px]:wrap-anywhere lg:rounded-card lg:border lg:border-border lg:px-5">
                <ProfileSection title="О себе">
                  <p className="text-sm leading-relaxed whitespace-pre-wrap text-secondary">
                    {profile.bio || 'Описание не добавлено'}
                  </p>
                </ProfileSection>
                <ProfileTerms
                  title="Интересы"
                  kind="tags"
                  type="INTEREST"
                  userId={account.userId}
                  ids={profile.tagIds ?? []}
                />
                <ProfileTerms
                  title="Hard skills"
                  kind="tags"
                  type="SKILL"
                  userId={account.userId}
                  ids={profile.tagIds ?? []}
                />
                <ProfileTerms
                  title="Цели"
                  kind="goals"
                  userId={account.userId}
                  ids={profile.goalIds ?? []}
                />
              </div>
              <div className="bg-background md:max-[1025px]:min-w-0 md:max-[1025px]:rounded-card md:max-[1025px]:border md:max-[1025px]:border-border md:max-[1025px]:p-5 md:max-[1025px]:wrap-anywhere lg:rounded-card lg:border lg:border-border lg:px-5">
                {profile.photos.length > 0 && (
                  <ProfileSection title="Фотографии">
                    <div className="grid grid-cols-3 gap-2">
                      {profile.photos.map(({ id, url }, index) => (
                        <img
                          key={id}
                          src={url}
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
                    <p className="break-all">
                      Портфолио:{' '}
                      {profile.portfolioUrl && /^https?:\/\//i.test(profile.portfolioUrl) ? (
                        <a
                          aria-label="Портфолио"
                          className="text-primary underline"
                          href={profile.portfolioUrl}
                          target="_blank"
                          rel="noreferrer"
                        >
                          {profile.portfolioUrl}
                        </a>
                      ) : (
                        'Не указано'
                      )}
                    </p>
                    {profile.resumeUrl && (
                      <a
                        className="text-primary underline"
                        href={profile.resumeUrl}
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
