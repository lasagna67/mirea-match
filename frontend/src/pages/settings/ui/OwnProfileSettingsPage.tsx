import { NotificationSettings } from '@/features/notification-settings/ui/NotificationSettings'
import { PushSettings } from '@/features/notification-settings/ui/PushSettings'
import { useNavigate } from 'react-router'
import type { ReactNode } from 'react'

import { useOwnProfile, useSaveProfilePrivacy } from '@/entities/profile'
import { useSessionStore } from '@/entities/session'
import { useThemeStore } from '@/shared/model/theme.store'
import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'
import { Switch } from '@/shared/ui/switch'

export function OwnProfileSettingsPage({ accountAction }: { accountAction?: ReactNode }) {
  const navigate = useNavigate()
  const userId = useSessionStore((state) => state.account?.userId ?? '')
  const loggingOut = useSessionStore((state) => state.loggingOut)
  const theme = useThemeStore((state) => state.theme)
  const setTheme = useThemeStore((state) => state.setTheme)
  const query = useOwnProfile()
  const mutation = useSaveProfilePrivacy(userId)
  const privacy = query.data?.privacy
  const disabled = loggingOut || mutation.isPending

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title="Настройки"
        onBack={() => void navigate('/profile')}
        className="mx-auto w-full max-w-[640px] md:bg-transparent md:px-6 md:py-6"
      />
      <div className="mx-auto w-full max-w-[640px] space-y-4 px-4 pb-8 md:px-6">
        <Card className="flex items-center justify-between gap-4">
          <h2 className="font-extrabold">Тёмная тема</h2>
          <Switch
            label="Тёмная тема"
            checked={theme === 'dark'}
            onChange={(checked) => setTheme(checked ? 'dark' : 'light')}
          />
        </Card>
        <Card className="space-y-4">
          <h2 className="font-extrabold">Приватность</h2>
          {query.isPending && <p role="status">Загрузка настроек…</p>}
          {query.isError && (
            <p role="alert" className="text-sm text-error">
              {query.error.message}{' '}
              <Button size="sm" variant="secondary" onClick={() => void query.refetch()}>
                Повторить
              </Button>
            </p>
          )}
          {privacy && (
            <>
              <div className="flex items-center justify-between gap-4 text-sm">
                <span>Показывать анкету в поиске</span>
                <Switch
                  label="Показывать анкету в поиске"
                  checked={privacy.discoveryEnabled}
                  disabled={disabled}
                  onChange={(discoveryEnabled) => mutation.mutate({ discoveryEnabled })}
                />
              </div>
              <div className="flex items-center justify-between gap-4 text-sm">
                <span>Показывать учебную группу</span>
                <Switch
                  label="Показывать учебную группу"
                  checked={privacy.showAcademicGroup}
                  disabled={disabled}
                  onChange={(showAcademicGroup) => mutation.mutate({ showAcademicGroup })}
                />
              </div>
              <label className="flex flex-col gap-2 text-sm">
                Доступ к анкете
                <select
                  className="rounded-button border border-input-border bg-background p-3"
                  value={privacy.profileAccess ?? ''}
                  disabled={disabled}
                  onChange={(event) => {
                    const value = event.target.value
                    if (value === 'LINKS' || value === 'MATCHES_ONLY')
                      mutation.mutate({ profileAccess: value })
                  }}
                >
                  {privacy.profileAccess === undefined && (
                    <option value="" disabled>
                      Не указан
                    </option>
                  )}
                  <option value="LINKS">По ссылке</option>
                  <option value="MATCHES_ONLY">Только при мэтче</option>
                </select>
              </label>
            </>
          )}
          {mutation.isPending && (
            <p role="status" className="text-sm">
              Сохранение…
            </p>
          )}
          {mutation.isError && (
            <p role="alert" className="text-sm text-error">
              {mutation.error.message} Повторите изменение.
            </p>
          )}
        </Card>
        <NotificationSettings key={userId} />
        <PushSettings key={`push-${userId}`} />
        {accountAction && (
          <div className="[&_button]:w-full [&_button]:text-error">{accountAction}</div>
        )}
      </div>
    </section>
  )
}
