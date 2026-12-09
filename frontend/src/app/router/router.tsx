import { createBrowserRouter, Navigate } from 'react-router'

import { AppLayout } from '@/app/layouts/AppLayout'

import type { Role } from '@/entities/session'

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

const demoRole: Role = 'student'

export const router = createBrowserRouter([
  {
    path: '/login',
    Component: LoginPage,
  },
  {
    path: '/onboarding',
    Component: OnboardingPage,
  },
  {
    element: <AppLayout role={demoRole} />,
    children: [
      {
        index: true,
        element: <Navigate to="/search" replace />,
      },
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
    path: '/chats/:chatId',
    Component: ChatPage,
  },
  {
    path: '*',
    Component: NotFoundPage,
  },
])
