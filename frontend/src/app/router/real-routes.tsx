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
import { SessionLogout } from '@/app/layouts/SessionLogout'
import { PageLoader } from '@/shared/ui/page-loader'

export const realRoutes: RouteObject[] = [
  {
    Component: RootLayout,
    HydrateFallback: PageLoader,
    children: [
      {
        Component: SessionBootstrap,
        children: [
          {
            Component: GuestGuard,
            children: [
              {
                path: 'login',
                lazy: async () => ({ Component: (await import('@/pages/login')).LoginPage }),
              },
            ],
          },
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
                lazy: async () => ({
                  Component: (await import('@/app/layouts/SessionLayout')).SessionLayout,
                }),
                children: [
                  { index: true, Component: SessionHome },
                  {
                    path: 'notifications',
                    lazy: async () => ({
                      Component: (await import('@/pages/notifications')).NotificationsPage,
                    }),
                  },
                  {
                    path: 'profile',
                    lazy: async () => ({
                      Component: (await import('@/pages/profile')).OwnProfilePage,
                    }),
                  },
                  {
                    path: 'profile/settings',
                    lazy: async () => {
                      const { OwnProfileSettingsPage } = await import('@/pages/settings')
                      return {
                        element: <OwnProfileSettingsPage accountAction={<SessionLogout />} />,
                      }
                    },
                  },
                  {
                    Component: SessionProfileGuard,
                    children: [
                      {
                        path: 'search',
                        lazy: async () => {
                          const { SearchPage } = await import('@/pages/search')
                          return { element: <SearchPage real /> }
                        },
                      },
                      {
                        path: 'search/filters',
                        lazy: async () => ({
                          Component: (await import('@/pages/search-filters')).SearchFiltersPage,
                        }),
                      },
                      {
                        path: 'search/:userId',
                        lazy: async () => ({
                          Component: (await import('@/pages/user-profile')).PublicProfilePage,
                        }),
                      },
                      {
                        path: 'matches',
                        lazy: async () => ({
                          Component: (await import('@/pages/matches')).MatchesPage,
                        }),
                      },
                      {
                        path: 'matches/:matchId/success',
                        lazy: async () => ({
                          Component: (await import('@/pages/match-success')).MatchSuccessPage,
                        }),
                      },
                      {
                        path: 'chats',
                        lazy: async () => ({
                          Component: (await import('@/pages/chats')).ChatsPage,
                        }),
                      },
                      {
                        path: 'chats/:chatId',
                        lazy: async () => ({
                          Component: (await import('@/pages/chat')).ChatPage,
                        }),
                      },
                      {
                        path: 'profile/edit',
                        lazy: async () => ({
                          Component: (await import('@/pages/profile-edit')).OwnProfileEditPage,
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
      {
        path: '*',
        lazy: async () => ({ Component: (await import('@/pages/not-found')).NotFoundPage }),
      },
    ],
  },
]
