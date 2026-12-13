import type { RouteObject } from 'react-router'

import { AppLayout } from '@/app/layouts/AppLayout'

import { DemoGuard, DemoGuestGuard, DemoHomeRedirect } from '@/app/layouts/DemoGuard'

import { ProfileGuard } from '@/app/layouts/ProfileGuard'

import { RootLayout } from '@/app/layouts/RootLayout'

import { PageLoader } from '@/shared/ui/page-loader'

export const routes: RouteObject[] = [
  {
    Component: RootLayout,
    HydrateFallback: PageLoader,

    children: [
      {
        Component: DemoGuestGuard,
        children: [
          {
            path: '/login',
            lazy: async () => ({ Component: (await import('@/pages/login')).LoginPage }),
          },
        ],
      },
      {
        Component: DemoGuard,

        children: [
          {
            index: true,
            Component: DemoHomeRedirect,
          },
          {
            Component: AppLayout,

            children: [
              {
                path: 'notifications',
                lazy: async () => ({
                  Component: (await import('@/pages/notifications')).NotificationsPage,
                }),
              },
              {
                Component: ProfileGuard,

                children: [
                  {
                    path: 'search',
                    lazy: async () => ({
                      Component: (await import('@/pages/search')).SearchPage,
                    }),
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
                      Component: (await import('@/pages/user-profile')).UserProfilePage,
                    }),
                  },
                ],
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
                path: 'events',
                lazy: async () => ({
                  Component: (await import('@/pages/events')).EventsPage,
                }),
              },
              {
                path: 'events/create',
                lazy: async () => ({
                  Component: (await import('@/pages/event-create')).EventCreatePage,
                }),
              },
              {
                path: 'events/:eventId',
                lazy: async () => ({
                  Component: (await import('@/pages/event-details')).EventDetailsPage,
                }),
              },
              {
                path: 'events/:eventId/edit',
                lazy: async () => ({
                  Component: (await import('@/pages/event-create')).EventCreatePage,
                }),
              },
              {
                path: 'chats/:chatId',
                lazy: async () => ({
                  Component: (await import('@/pages/chat')).ChatPage,
                }),
              },
              {
                path: 'chats',
                lazy: async () => ({
                  Component: (await import('@/pages/chats')).ChatsPage,
                }),
              },
              {
                path: 'profile',
                lazy: async () => ({
                  Component: (await import('@/pages/profile')).ProfilePage,
                }),
              },
              {
                path: 'profile/edit',
                lazy: async () => ({
                  Component: (await import('@/pages/profile-edit')).ProfileEditPage,
                }),
              },
              {
                path: 'profile/settings',
                lazy: async () => ({
                  Component: (await import('@/pages/settings')).SettingsPage,
                }),
              },
              {
                path: 'reports/:reportId?',
                lazy: async () => ({
                  Component: (await import('@/pages/reports')).ReportsPage,
                }),
              },
            ],
          },
          {
            element: <ProfileGuard mode="onboarding" />,

            children: [
              {
                path: 'onboarding',
                lazy: async () => ({
                  Component: (await import('@/pages/onboarding')).OnboardingPage,
                }),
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
