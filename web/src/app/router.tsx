import { lazy } from 'react'
import { createBrowserRouter } from 'react-router'
import RequireAuth from '../auth/RequireAuth'
import RouteElement from './RouteElement'
import {
  HomePage,
  PricingPage,
  GuestPage,
  MenuPage,
  OrderPage,
  PanelPage,
  LoginPage,
  AdminPage,
} from './routeComponents'

const routes = [
  {
    path: '/',
    element: (
      <RouteElement>
        <HomePage />
      </RouteElement>
    ),
  },
  {
    path: '/t/:qrToken',
    element: (
      <RouteElement>
        <GuestPage />
      </RouteElement>
    ),
  },
  {
    path: '/login',
    element: (
      <RouteElement>
        <LoginPage />
      </RouteElement>
    ),
  },
  {
    path: '/panel/*',
    element: (
      <RouteElement>
        <RequireAuth>
          <PanelPage />
        </RequireAuth>
      </RouteElement>
    ),
  },
  {
    path: '/admin/*',
    element: (
      <RouteElement>
        <AdminPage />
      </RouteElement>
    ),
  },
  {
    path: '/pricing',
    element: (
      <RouteElement>
        <PricingPage />
      </RouteElement>
    ),
  },
  {
    path: '/m/:slug',
    element: (
      <RouteElement>
        <MenuPage />
      </RouteElement>
    ),
  },
  {
    path: '/o/:orderId',
    element: (
      <RouteElement>
        <OrderPage />
      </RouteElement>
    ),
  },
]

if (import.meta.env.DEV) {
  const ComponentShowcase = lazy(() => import('../routes/dev/ComponentShowcase'))

  routes.push({
    path: '/dev/components',
    element: (
      <RouteElement>
        <ComponentShowcase />
      </RouteElement>
    ),
  })
}

const router = createBrowserRouter(routes)

export default router
