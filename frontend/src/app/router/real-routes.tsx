import type { RouteObject } from 'react-router'

import { RootLayout } from '@/app/layouts/RootLayout'
import {
  AuthGuard,
  GuestGuard,
  RoleGuard,
  SessionBootstrap,
  SessionHome,
  SessionProfileGuard,
} from '@/app/layouts/SessionGuards'
import { SessionLayout } from '@/app/layouts/SessionLayout'
import { LoginPage } from '@/pages/login'
import { NotFoundPage } from '@/pages/not-found'
import { PageLoader } from '@/shared/ui/page-loader'

function pending(title: string, description = 'Этот раздел ещё не подключён к серверу.') {
  return (
    <section className="space-y-2 p-6">
      <h1 className="text-xl font-extrabold">{title}</h1>
      <p className="text-sm text-secondary">{description}</p>
    </section>
  )
}

export const realRoutes: RouteObject[] = [
  {
    Component: RootLayout,
    HydrateFallback: PageLoader,
    children: [
      {
        Component: SessionBootstrap,
        children: [
          { Component: GuestGuard, children: [{ path: 'login', Component: LoginPage }] },
          {
            Component: AuthGuard,
            children: [
              {
                Component: SessionLayout,
                children: [
                  { index: true, Component: SessionHome },
                  {
                    element: <SessionProfileGuard onboarding />,
                    children: [
                      {
                        path: 'onboarding',
                        lazy: async () => {
                          const { OwnProfileEditPage } = await import('@/pages/profile-edit')
                          return { element: <OwnProfileEditPage onboarding /> }
                        },
                      },
                    ],
                  },
                  {
                    Component: SessionProfileGuard,
                    children: [
                      { path: 'search', element: pending('Поиск') },
                      { path: 'search/filters', element: pending('Фильтры поиска') },
                      { path: 'search/:userId', element: pending('Анкета пользователя') },
                      { path: 'matches', element: pending('Мэтчи') },
                      { path: 'matches/:matchId/success', element: pending('Мэтчи') },
                      { path: 'chats', element: pending('Чаты') },
                      { path: 'chats/:chatId', element: pending('Чат') },
                      {
                        path: 'profile',
                        lazy: async () => ({
                          Component: (await import('@/pages/profile')).OwnProfilePage,
                        }),
                      },
                      {
                        path: 'profile/edit',
                        lazy: async () => ({
                          Component: (await import('@/pages/profile-edit')).OwnProfileEditPage,
                        }),
                      },
                      {
                        path: 'profile/settings',
                        lazy: async () => ({
                          Component: (await import('@/pages/settings')).OwnProfileSettingsPage,
                        }),
                      },
                      { path: 'events', element: pending('События') },
                      { path: 'events/:eventId', element: pending('Событие') },
                    ],
                  },
                  {
                    element: <RoleGuard roles={['TEACHER', 'ADMIN']} />,
                    children: [
                      { path: 'events/create', element: pending('Управление мероприятиями') },
                      { path: 'events/:eventId/edit', element: pending('Управление мероприятием') },
                    ],
                  },
                  {
                    element: <RoleGuard roles={['ADMIN']} />,
                    children: [{ path: 'reports', element: pending('Модерация жалоб') }],
                  },
                ],
              },
            ],
          },
        ],
      },
      { path: '*', Component: NotFoundPage },
    ],
  },
]
