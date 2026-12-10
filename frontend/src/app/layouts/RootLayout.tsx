import { Outlet, useNavigation } from 'react-router'

export function RootLayout() {
  const navigation = useNavigation()

  const isNavigating = navigation.state !== 'idle'

  return (
    <>
      {isNavigating && (
        <div
          role="status"
          aria-label="Загрузка страницы"
          className="pointer-events-none fixed inset-x-0 top-0 z-50 h-0.5 overflow-hidden bg-selected"
        >
          <div className="h-full w-1/3 animate-pulse bg-primary" />
        </div>
      )}

      <Outlet />
    </>
  )
}
