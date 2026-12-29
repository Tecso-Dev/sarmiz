import { Suspense, type ReactNode } from 'react'
import { useLocation } from 'react-router'
import ErrorBoundary from './ErrorBoundary'
import { Loading } from './routeComponents'

function RouteElement({ children }: { children: ReactNode }) {
  const { pathname } = useLocation()

  return (
    <ErrorBoundary resetKey={pathname}>
      <Suspense fallback={<Loading />}>{children}</Suspense>
    </ErrorBoundary>
  )
}

export default RouteElement
