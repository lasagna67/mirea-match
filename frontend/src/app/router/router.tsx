import { createBrowserRouter } from 'react-router'

import { AppLayout } from '@/app/layouts/AppLayout'

import { DemoGuard, DemoHomeRedirect } from '@/app/layouts/DemoGuard'

import { LoginPage } from '@/pages/login'
import { OnboardingPage } from '@/pages/onboarding'
import { SearchPage } from '@/pages/search'
import { SearchFiltersPage } from '@/pages/search-filters'
import { UserProfilePage } from '@/pages/user-profile'
import { MatchesPage } from '@/pages/matches'
import { MatchSuccessPage } from '@/pages/match-success'
import { EventsPage } from '@/pages/events'
import { EventDetailsPage } from '@/pages/event-details'
import { EventCreatePage } from '@/pages/event-create'
import { ChatsPage } from '@/pages/chats'
import { ChatPage } from '@/pages/chat'
import { ProfilePage } from '@/pages/profile'
import { ProfileEditPage } from '@/pages/profile-edit'
import { SettingsPage } from '@/pages/settings'
import { ReportsPage } from '@/pages/reports'
import { NotFoundPage } from '@/pages/not-found'
import { ProfileGuard } from '@/app/layouts/ProfileGuard'

export const router = createBrowserRouter([
  {
    path: '/login',
    Component: LoginPage,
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
            Component: ProfileGuard,
            children: [
              {
                path: 'search',
                Component: SearchPage,
              },
              {
                path: 'search/filters',
                Component: SearchFiltersPage,
              },
              {
                path: 'search/:userId',
                Component: UserProfilePage,
              },
            ],
          },
          {
            path: 'matches',
            Component: MatchesPage,
          },
          {
            path: 'matches/:matchId/success',
            Component: MatchSuccessPage,
          },
          {
            path: 'events',
            Component: EventsPage,
          },
          {
            path: 'events/create',
            Component: EventCreatePage,
          },
          {
            path: 'events/:eventId',
            Component: EventDetailsPage,
          },
          {
            path: '/events/:eventId/edit',
            element: <EventCreatePage />,
          },
          {
            path: 'chats',
            Component: ChatsPage,
          },
          {
            path: 'profile',
            Component: ProfilePage,
          },
          {
            path: 'profile/edit',
            Component: ProfileEditPage,
          },
          {
            path: 'profile/settings',
            Component: SettingsPage,
          },
          {
            path: 'reports',
            Component: ReportsPage,
          },
        ],
      },
      {
        element: <ProfileGuard mode="onboarding" />,
        children: [
          {
            path: 'onboarding',
            Component: OnboardingPage,
          },
        ],
      },
      {
        path: 'chats/:chatId',
        Component: ChatPage,
      },
    ],
  },
  {
    path: '*',
    Component: NotFoundPage,
  },
])
