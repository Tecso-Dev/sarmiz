import { cleanup, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import i18n from '../i18n/config'
import { AuthProvider } from '../auth/AuthContext'
import AdminPage from './admin/AdminPage'
import GuestPage from './guest/GuestPage'
import MenuPage from './guest/MenuPage'
import OrderPage from './guest/OrderPage'
import HomePage from './landing/HomePage'
import PricingPage from './landing/PricingPage'
import PanelPage from './panel/PanelPage'

const pages = [
  { name: 'AdminPage', Page: AdminPage, expected: ['Sarmiz Admin Panel'] },
  { name: 'GuestPage', Page: GuestPage, expected: ['Sarmiz Guest Menu'] },
  { name: 'MenuPage', Page: MenuPage, expected: ['Restaurant Menu'] },
  { name: 'OrderPage', Page: OrderPage, expected: ['Order Tracking'] },
  {
    name: 'HomePage',
    Page: HomePage,
    expected: ['Welcome to Sarmiz', 'Restaurant Menu'],
  },
  { name: 'PricingPage', Page: PricingPage, expected: ['Sarmiz Pricing'] },
  { name: 'PanelPage', Page: PanelPage, expected: ['Create your business'] },
]

describe('Pages in English', () => {
  beforeEach(async () => {
    await waitFor(() => {
      expect(i18n.isInitialized).toBe(true)
    })

    await i18n.changeLanguage('en')
  })

  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('fa')
  })

  it.each(pages)('$name displays English text', ({ Page, expected }) => {
    render(
      <AuthProvider>
        <Page />
      </AuthProvider>,
    )

    const main = screen.getByRole('main')

    for (const text of expected) {
      expect(screen.getByText(text)).toBeInTheDocument()
    }

    // The Persian language name on the language button is intentional.
    const content = main.cloneNode(true) as HTMLElement
    content.querySelectorAll('button').forEach((button) => button.remove())

    expect(content.textContent).not.toMatch(/[\u0600-\u06FF]/)
  })
})
