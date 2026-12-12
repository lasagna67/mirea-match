import { useQuery } from '@tanstack/react-query'

import { useNavigate, useParams, useSearchParams } from 'react-router'

import { discoveryQueries, getSearchPath, readSearchParams } from '@/entities/discovery'

import { getPublicProfile } from '@/entities/profile'
import { useSessionStore } from '@/entities/session'
import { normalizeApiError } from '@/shared/api'

import { Avatar } from '@/shared/ui/avatar'
import { Badge } from '@/shared/ui/badge'
import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'
import { useLocation } from 'react-router'

import { ReportUserButton } from '@/features/report-user'

function ProfileTags({ title, tags }: { title: string; tags: string[] }) {
  return (
    <section className="space-y-3 border-t border-border pt-4">
      <h2 className="font-extrabold">{title}</h2>

      {tags.length ? (
        <div className="flex flex-wrap gap-2">
          {tags.map((tag) => (
            <Badge key={tag}>{tag}</Badge>
          ))}
        </div>
      ) : (
        <p className="text-sm text-muted">Не указано</p>
      )}
    </section>
  )
}

export function UserProfilePage() {
  const navigate = useNavigate()

  const location = useLocation()

  const { userId = '' } = useParams()

  const [params] = useSearchParams()

  const {
    data: candidate,
    isPending,
    isError,
    error,
    refetch,
  } = useQuery(discoveryQueries.detail(userId))

  function goBack() {
    if (location.state?.from === 'matches') {
      navigate('/matches', {
        replace: true,
      })

      return
    }

    navigate(getSearchPath(readSearchParams(params)), { replace: true })
  }

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title="Анкета студента"
        onBack={goBack}
        action={<ReportUserButton key={userId} targetUserId={userId ?? ''} />}
        className="md:bg-transparent md:px-8 md:py-6"
      />

      <div className="mx-auto max-w-[1100px] px-4 pb-8 md:px-8">
        {!userId ? (
          <Card>
            <p>Анкета не найдена</p>
          </Card>
        ) : isPending ? (
          <div role="status" aria-label="Загрузка анкеты" className="grid gap-4 lg:grid-cols-2">
            <div className="h-80 animate-pulse rounded-card bg-tag" />

            <div className="h-80 animate-pulse rounded-card bg-tag" />
          </div>
        ) : isError ? (
          <Card className="space-y-4">
            <p className="text-error">{error.message}</p>

            <Button onClick={() => void refetch()}>Повторить</Button>
          </Card>
        ) : (
          <div className="grid gap-5 lg:grid-cols-[minmax(0,390px)_minmax(0,1fr)] lg:items-start">
            <div className="space-y-3">
              <div className="flex aspect-[4/5] items-center justify-center overflow-hidden rounded-card bg-selected">
                {candidate.photos[0] ? (
                  <img
                    src={candidate.photos[0]}
                    alt={`${candidate.firstName} ${candidate.lastName}`}
                    loading="eager"
                    decoding="async"
                    className="size-full object-cover"
                  />
                ) : (
                  <Avatar
                    name={`${candidate.firstName} ${candidate.lastName}`}
                    size="xl"
                    className="size-32 bg-background text-5xl"
                  />
                )}
              </div>

              {candidate.photos.length > 1 && (
                <div className="grid grid-cols-2 gap-3">
                  {candidate.photos.slice(1).map((photo, index) => (
                    <img
                      key={index}
                      src={photo}
                      alt={`Фотография ${index + 2}`}
                      loading="lazy"
                      decoding="async"
                      className="aspect-square w-full rounded-card object-cover"
                    />
                  ))}
                </div>
              )}
            </div>

            <Card className="space-y-5">
              <div className="space-y-2">
                <h2 className="text-3xl font-extrabold tracking-tight md:text-4xl">
                  {candidate.firstName} {candidate.lastName}
                </h2>

                <p className="text-sm text-secondary">
                  {[candidate.institute, candidate.course && `${candidate.course} курс`]
                    .filter(Boolean)
                    .join(' · ')}
                </p>
              </div>

              <section className="space-y-2">
                <h2 className="font-extrabold">О себе</h2>

                <p className="text-sm leading-relaxed whitespace-pre-wrap text-secondary">
                  {candidate.bio || 'Описание не указано'}
                </p>
              </section>

              <ProfileTags title="Интересы" tags={candidate.interests} />

              <ProfileTags title="Hard skills" tags={candidate.skills} />

              <ProfileTags title="Цели" tags={candidate.goals} />
            </Card>
          </div>
        )}
      </div>
    </section>
  )
}

export function PublicProfilePage() {
  const { userId = '' } = useParams()
  const accountId = useSessionStore((state) => state.account?.userId)
  const profile = useQuery({
    queryKey: ['public-profile', accountId, userId],
    queryFn: ({ signal }) => getPublicProfile(userId, signal),
    enabled: Boolean(accountId && userId),
  })
  const data = profile.data
  const notFound = normalizeApiError(profile.error).status === 404

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title="Анкета пользователя"
        action={data && !profile.isError && <ReportUserButton real targetUserId={data.userId} />}
        className="md:bg-transparent md:px-8 md:py-6"
      />
      <div className="mx-auto max-w-[1100px] px-4 pb-8 md:px-8">
        {profile.isPending ? (
          <p role="status" className="text-sm text-muted">
            Загрузка анкеты…
          </p>
        ) : profile.isError ? (
          <Card className="space-y-4">
            <p role="alert" className="text-error">
              {notFound ? 'Анкета недоступна.' : 'Не удалось загрузить анкету.'}
            </p>
            {!notFound && <Button onClick={() => void profile.refetch()}>Повторить</Button>}
          </Card>
        ) : data ? (
          <Card className="space-y-5">
            <div className="flex items-center gap-4">
              <Avatar name={data.displayName} src={data.avatarUrl ?? undefined} size="lg" />
              <div className="min-w-0 wrap-anywhere">
                <h2 className="text-xl font-extrabold">{data.displayName}</h2>
                <p className="text-sm text-secondary">
                  {[data.institute, data.course && `${data.course} курс`, data.academicGroup]
                    .filter(Boolean)
                    .join(' · ')}
                </p>
              </div>
            </div>
            {data.bio && <p className="text-sm wrap-anywhere whitespace-pre-wrap">{data.bio}</p>}
            {data.tags?.length ? (
              <ProfileTags title="Теги" tags={data.tags.map(({ title }) => title)} />
            ) : null}
            {data.goals?.length ? (
              <ProfileTags title="Цели" tags={data.goals.map(({ title }) => title)} />
            ) : null}
          </Card>
        ) : null}
      </div>
    </section>
  )
}
