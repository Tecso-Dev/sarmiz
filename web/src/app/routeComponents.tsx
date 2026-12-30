import { lazy } from 'react'
import { useTranslation } from 'react-i18next'

export const HomePage = lazy(() => import('../routes/landing/HomePage'))
export const GuestPage = lazy(() => import('../routes/guest/GuestPage'))
export const PanelPage = lazy(() => import('../routes/panel/PanelPage'))
export const MenuEditorPage = lazy(() => import('../routes/panel/menu/MenuEditorPage'))
export const OptionEditorPage = lazy(() => import('../routes/panel/menu/OptionEditorPage'))
export const AdminPage = lazy(() => import('../routes/admin/AdminPage'))

export function Loading() {
  const { t } = useTranslation()

  return <p>{t('loading')}</p>
}

export const PricingPage = lazy(() => import('../routes/landing/PricingPage'))
export const MenuPage = lazy(() => import('../routes/guest/MenuPage'))
export const OrderPage = lazy(() => import('../routes/guest/OrderPage'))
export const LoginPage = lazy(() => import('../routes/auth/LoginPage'))
