import { Link } from 'react-router'
import { Settings } from 'lucide-react'

import { AvatarEditor } from '@/features/edit-avatar'
import { useCatalogTitles } from '@/entities/catalog'
import type { CatalogKind, TagType } from '@/entities/catalog'
import { useOwnProfile } from '@/entities/profile'
import { useSessionStore } from '@/entities/session'
import { Avatar } from '@/shared/ui/avatar'
import { Badge } from '@/shared/ui/badge'
import { Button } from '@/shared/ui/button'
import { PageHeader } from '@/shared/ui/page-header'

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
    <section className="space-y-3 border-t border-border py-4 md:max-[1025px]:pb-0">
      <h2 className="font-extrabold lg:text-section">{title}</h2>
      {!visibleIds.length && <p className="text-sm text-secondary">Пока ничего не добавлено</p>}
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
    </section>
  )
}

export function OwnProfilePage() {
  const account = useSessionStore((state) => state.account)
  const query = useOwnProfile()
  const profile = query.data
  const name = [profile?.firstName, profile?.lastName].filter(Boolean).join(' ')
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
        {account && (
          <div className="space-y-4 rounded-card border border-border bg-background p-5">
            <div className="flex flex-wrap items-center gap-4 md:max-[1025px]:flex-nowrap">
              <Avatar name={name || account.email} src={profile?.avatarUrl} size="xl" />
              <div className="min-w-0 space-y-1 wrap-anywhere md:max-[1025px]:flex-1">
                {name && <h2 className="text-xl font-extrabold">{name}</h2>}
                <p className="text-sm text-secondary">{account.email}</p>
                <p className="text-sm text-secondary">{account.role}</p>
                <p className="text-sm">
                  {(profile?.state ?? account.profileState) === 'COMPLETE'
                    ? 'Анкета заполнена'
                    : 'Анкета не заполнена'}
                </p>
              </div>
            </div>
            {profile !== undefined && (
              <Link
                to={profile.state === 'INCOMPLETE' ? '/onboarding' : '/profile/edit'}
                className="inline-block text-sm font-bold text-primary underline"
              >
                Редактировать анкету
              </Link>
            )}
            {profile && (
              <>
                <AvatarEditor
                  key={account.userId}
                  userId={account.userId}
                  name={name || account.email}
                  avatarUrl={profile.avatarUrl}
                  showCurrent={false}
                />
                <p className="text-sm wrap-anywhere text-secondary">
                  {[
                    profile.institute,
                    profile.course ? `${profile.course} курс` : undefined,
                    profile.academicGroup,
                  ]
                    .filter(Boolean)
                    .join(' · ')}
                </p>
                {profile.bio && (
                  <p className="text-sm wrap-anywhere whitespace-pre-wrap">{profile.bio}</p>
                )}
                {profile.telegram && (
                  <p className="text-sm break-all">Telegram: {profile.telegram}</p>
                )}
                {profile.portfolioUrl && /^https?:\/\//.test(profile.portfolioUrl) && (
                  <a
                    className="text-sm text-primary underline"
                    href={profile.portfolioUrl}
                    target="_blank"
                    rel="noreferrer"
                  >
                    Портфолио
                  </a>
                )}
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
              </>
            )}
          </div>
        )}
      </div>
    </section>
  )
}
