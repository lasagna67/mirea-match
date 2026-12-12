import type { RouteObject } from 'react-router'

import { RootLayout } from '@/app/layouts/RootLayout'
import {
  AuthGuard,
  EventProfileGuard,
  GuestGuard,
  RoleGuard,
  SessionBootstrap,
  SessionHome,
  SessionOnboardingLayout,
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
                element: <SessionProfileGuard onboarding />,
                children: [
                  {
                    Component: SessionOnboardingLayout,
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
                ],
              },
              {
                Component: SessionLayout,
                children: [
                  { index: true, Component: SessionHome },
                  {
                    Component: SessionProfileGuard,
                    children: [
                      { path: 'search', element: pending('Поиск') },
                      { path: 'search/filters', element: pending('Фильтры поиска') },
                      {
                        path: 'search/:userId',
                        lazy: async () => ({
                          Component: (await import('@/pages/user-profile')).PublicProfilePage,
                        }),
                      },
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
                    ],
                  },
                  {
                    Component: EventProfileGuard,
                    children: [
                      {
                        path: 'events',
                        lazy: async () => {
                          const { EventsPage } = await import('@/pages/events')
                          return { element: <EventsPage real /> }
                        },
                      },
                      {
                        path: 'events/:eventId',
                        lazy: async () => {
                          const { EventDetailsPage } = await import('@/pages/event-details')
                          return { element: <EventDetailsPage real /> }
                        },
                      },
                    ],
                  },
                  {
                    element: <RoleGuard roles={['TEACHER', 'ADMIN']} />,
                    children: [
                      {
                        path: 'events/create',
                        lazy: async () => {
                          const { EventCreatePage } = await import('@/pages/event-create')
                          return { element: <EventCreatePage real /> }
                        },
                      },
                      {
                        path: 'events/:eventId/edit',
                        lazy: async () => {
                          const { EventCreatePage } = await import('@/pages/event-create')
                          return { element: <EventCreatePage real /> }
                        },
                      },
                    ],
                  },
                  {
                    element: <RoleGuard roles={['ADMIN']} />,
                    children: [
                      {
                        path: 'reports/:reportId?',
                        lazy: async () => {
                          const { ReportsPage } = await import('@/pages/reports')
                          return { element: <ReportsPage real /> }
                        },
                      },
                    ],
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
