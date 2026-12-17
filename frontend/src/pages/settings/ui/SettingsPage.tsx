import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { LogOut } from 'lucide-react'

import { Navigate, useNavigate } from 'react-router'

import { profileApi, profileKeys, profileQueries } from '@/entities/profile'

import type { Profile, ProfilePrivacyPatch } from '@/entities/profile'

import { notificationApi, notificationKeys, notificationQueries } from '@/entities/notification'

import type { NotificationCategoryCode, NotificationSettings } from '@/entities/notification'

import { useDemoSessionStore } from '@/entities/session'

import { useThemeStore } from '@/shared/model/theme.store'

import { useSearchNavigationStore } from '@/entities/discovery'

import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { Switch } from '@/shared/ui/switch'
import { PageHeader } from '@/shared/ui/page-header'

type SettingRowProps = {
  title: string
  description?: string
  checked: boolean
  disabled?: boolean
  onChange: (checked: boolean) => void
}

function SettingRow({ title, description, checked, disabled, onChange }: SettingRowProps) {
  return (
    <div className="flex items-center justify-between gap-4 py-2">
      <div className="min-w-0 flex-1 space-y-1">
        <p className="text-sm font-bold text-foreground">{title}</p>

        {description && <p className="text-xs leading-relaxed text-muted">{description}</p>}
      </div>

      <Switch label={title} checked={checked} disabled={disabled} onChange={onChange} />
    </div>
  )
}

export function SettingsPage() {
  const theme = useThemeStore((state) => state.theme)

  const setTheme = useThemeStore((state) => state.setTheme)

  const navigate = useNavigate()

  const queryClient = useQueryClient()

  const role = useDemoSessionStore((state) => state.role)

  const logout = useDemoSessionStore((state) => state.logout)

  const resetSearch = useSearchNavigationStore((state) => state.resetSearch)

  const profile = useQuery(profileQueries.own(role))

  const notifications = useQuery(notificationQueries.settings(role))

  // Privacy mutation
  const updatePrivacy = useMutation({
    mutationFn: (input: ProfilePrivacyPatch) =>
      role
        ? profileApi.updatePrivacy(role, input)
        : Promise.reject(new Error('Нет активной сессии')),

    retry: false,

    onSuccess: async (privacy) => {
      await queryClient.cancelQueries({
        queryKey: profileKeys.own(role),
      })

      queryClient.setQueryData<Profile>(profileKeys.own(role), (previous) =>
        previous
          ? {
              ...previous,
              privacy,
            }
          : previous,
      )
    },
  })

  // Notification mutation
  const updateNotification = useMutation({
    mutationFn: ({
      categoryCode,
      enabled,
    }: {
      categoryCode: NotificationCategoryCode
      enabled: boolean
    }) => notificationApi.setEnabled(role ?? '', categoryCode, { enabled }),

    retry: false,

    onSuccess: async (setting) => {
      await queryClient.cancelQueries({
        queryKey: notificationKeys.settings(role),
      })

      queryClient.setQueryData<NotificationSettings>(notificationKeys.settings(role), (previous) =>
        previous
          ? {
              ...previous,

              items: previous.items.map((item) =>
                item.categoryCode === setting.categoryCode ? setting : item,
              ),
            }
          : previous,
      )
    },
  })

  function handleLogout() {
    const confirmed = window.confirm('Выйти из аккаунта?')

    if (!confirmed) return

    logout()

    resetSearch()

    queryClient.clear()

    navigate('/login', {
      replace: true,
    })
  }

  if (!role) {
    return <Navigate to="/login" replace />
  }

  const privacy = profile.data?.privacy
  const notificationItems =
    notifications.data?.items.filter((item) => item.categoryCode !== 'new_message') ?? []

  const isSaving = updatePrivacy.isPending || updateNotification.isPending

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title="Настройки"
        onBack={() => navigate('/profile')}
        className="mx-auto w-full max-w-[640px] md:bg-transparent md:px-6 md:py-6"
      />

      <div className="mx-auto w-full max-w-[640px] space-y-4 px-4 pb-8 md:px-6">
        {/* Appearance */}
        <Card className="space-y-3">
          <h2 className="font-extrabold text-foreground">Внешний вид</h2>

          <SettingRow
            title="Тёмная тема"
            description="Изменить оформление приложения."
            checked={theme === 'dark'}
            onChange={(checked) => setTheme(checked ? 'dark' : 'light')}
          />
        </Card>

        {/* University account */}
        <Card className="space-y-2">
          <h2 className="font-extrabold text-foreground">Университетская почта</h2>

          {profile.isPending ? (
            <div className="h-5 w-48 animate-pulse rounded-md bg-tag" />
          ) : profile.isError && !profile.data ? (
            <div className="space-y-2">
              <p className="text-sm text-error">Не удалось загрузить профиль</p>

              <Button variant="secondary" size="sm" onClick={() => void profile.refetch()}>
                Повторить
              </Button>
            </div>
          ) : (
            <p className="text-sm wrap-break-word text-secondary">{profile.data?.email}</p>
          )}

          <p className="text-xs text-muted">Управляется университетом.</p>
        </Card>

        {/* Privacy */}
        {role && (
          <Card className="space-y-3">
            <h2 className="font-extrabold text-foreground">Приватность</h2>

            {profile.isPending ? (
              <div className="h-24 animate-pulse rounded-xl bg-tag" />
            ) : privacy ? (
              <>
                <SettingRow
                  title="Показывать анкету в поиске"
                  description="Другие студенты смогут увидеть твою анкету."
                  checked={privacy.discoveryEnabled}
                  disabled={updatePrivacy.isPending}
                  onChange={(checked) =>
                    updatePrivacy.mutate({
                      discoveryEnabled: checked,
                    })
                  }
                />

                <div className="h-px bg-border" />

                <SettingRow
                  title="Показывать учебную группу"
                  description="Номер группы будет виден в полной анкете."
                  checked={privacy.showAcademicGroup}
                  disabled={updatePrivacy.isPending}
                  onChange={(checked) =>
                    updatePrivacy.mutate({
                      showAcademicGroup: checked,
                    })
                  }
                />
                <label className="flex flex-col gap-1.5 text-sm font-bold">
                  Доступ к анкете
                  <select
                    value={privacy.profileAccess}
                    disabled={updatePrivacy.isPending}
                    className="rounded-button border border-input-border bg-background p-3 text-field font-normal"
                    onChange={(event) => {
                      const value = event.target.value
                      if (value === 'LINKS' || value === 'MATCHES_ONLY')
                        updatePrivacy.mutate({ profileAccess: value })
                    }}
                  >
                    <option value="LINKS">По ссылке</option>
                    <option value="MATCHES_ONLY">Только мэтчи</option>
                  </select>
                </label>
              </>
            ) : (
              <p className="text-sm text-muted">Настройки приватности недоступны.</p>
            )}

            {updatePrivacy.isError && (
              <p role="alert" className="text-xs text-error">
                {updatePrivacy.error.message}
              </p>
            )}

            {updatePrivacy.isPending && (
              <p role="status" className="text-xs text-muted">
                Сохранение...
              </p>
            )}
          </Card>
        )}

        {/* Notifications */}
        <Card className="space-y-3">
          <h2 className="font-extrabold text-foreground">Уведомления</h2>

          {notifications.isPending ? (
            <div className="h-28 animate-pulse rounded-xl bg-tag" />
          ) : notifications.isError && !notifications.data ? (
            <div className="space-y-3">
              <p className="text-sm text-error">{notifications.error.message}</p>

              <Button variant="secondary" size="sm" onClick={() => void notifications.refetch()}>
                Повторить
              </Button>
            </div>
          ) : notificationItems.length ? (
            <div className="divide-y divide-border">
              {notificationItems.map((setting) => (
                <SettingRow
                  key={setting.categoryCode}
                  title={setting.title}
                  checked={setting.enabled}
                  disabled={updateNotification.isPending}
                  onChange={(enabled) =>
                    updateNotification.mutate({
                      categoryCode: setting.categoryCode,
                      enabled,
                    })
                  }
                />
              ))}
            </div>
          ) : (
            <p className="text-sm text-muted">Нет доступных категорий.</p>
          )}

          {updateNotification.isError && (
            <p role="alert" className="text-xs text-error">
              {updateNotification.error.message}
            </p>
          )}

          {updateNotification.isPending && (
            <p role="status" className="text-xs text-muted">
              Сохранение...
            </p>
          )}
        </Card>

        {/* Logout */}
        <Button
          variant="secondary"
          className="w-full text-error"
          disabled={isSaving}
          onClick={handleLogout}
        >
          <LogOut size={18} />
          Выйти из аккаунта
        </Button>
      </div>
    </section>
  )
}
