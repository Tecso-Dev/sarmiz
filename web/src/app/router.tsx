import { lazy, Suspense } from 'react'
import { createBrowserRouter } from 'react-router'
import RequireAuth from '../auth/RequireAuth'
import {
  HomePage,
  PricingPage,
  GuestPage,
  MenuPage,
  OrderPage,
  PanelPage,
  MenuEditorPage,
  OptionEditorPage,
  LoginPage,
  AdminPage,
  Loading,
} from './routeComponents'

const routes = [
  {
    path: '/',
    element: (
      <Suspense fallback={<Loading />}>
        <HomePage />
      </Suspense>
    ),
  },
  {
    path: '/t/:qrToken',
    element: (
      <Suspense fallback={<Loading />}>
        <GuestPage />
      </Suspense>
    ),
  },
  {
    path: '/login',
    element: (
      <Suspense fallback={<Loading />}>
        <LoginPage />
      </Suspense>
    ),
  },
  {
    path: '/panel/menu',
    element: (
      <RequireAuth>
        <Suspense fallback={<Loading />}>
          <MenuEditorPage />
        </Suspense>
      </RequireAuth>
    ),
  },
  {
    path: '/panel/menu/items/:itemId/options',
    element: (
      <RequireAuth>
        <Suspense fallback={<Loading />}>
          <OptionEditorPage />
        </Suspense>
      </RequireAuth>
    ),
  },
  {
    path: '/panel/*',
    element: (
      <RequireAuth>
        <Suspense fallback={<Loading />}>
          <PanelPage />
        </Suspense>
      </RequireAuth>
    ),
  },
  {
    path: '/admin/*',
    element: (
      <Suspense fallback={<Loading />}>
        <AdminPage />
      </Suspense>
    ),
  },
  {
    path: '/pricing',
    element: (
      <Suspense fallback={<Loading />}>
        <PricingPage />
      </Suspense>
    ),
  },
  {
    path: '/m/:slug',
    element: (
      <Suspense fallback={<Loading />}>
        <MenuPage />
      </Suspense>
    ),
  },
  {
    path: '/o/:orderId',
    element: (
      <Suspense fallback={<Loading />}>
        <OrderPage />
      </Suspense>
    ),
  },
]

if (import.meta.env.DEV) {
  const ComponentShowcase = lazy(() => import('../routes/dev/ComponentShowcase'))

  routes.push({
    path: '/dev/components',
    element: (
      <Suspense fallback={<Loading />}>
        <ComponentShowcase />
      </Suspense>
    ),
  })
}

const router = createBrowserRouter(routes)

export default router
