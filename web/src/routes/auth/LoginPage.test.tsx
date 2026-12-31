import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import i18n from '../../i18n/config'
import { AuthProvider } from '../../auth/AuthContext'
import RequireAuth from '../../auth/RequireAuth'
import PanelPage from '../panel/PanelPage'
import LoginPage from './LoginPage'

function LocationProbe() {
  const location = useLocation()

  return (
    <output data-testid="location">
      {`${location.pathname}${location.search}${location.hash}`}
    </output>
  )
}

describe('LoginPage and panel flow', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })

  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('fa')
  })

  it('returns to the requested panel route, creates a venue and signs out', () => {
    render(
      <AuthProvider>
        <MemoryRouter initialEntries={['/panel/kitchen?tab=1#orders']}>
          <Routes>
            <Route path="/login" element={<LoginPage />} />
            <Route
              path="/panel/*"
              element={
                <RequireAuth>
                  <>
                    <PanelPage />
                    <LocationProbe />
                  </>
                </RequireAuth>
              }
            />
          </Routes>
        </MemoryRouter>
      </AuthProvider>,
    )

    expect(screen.getByRole('heading', { name: 'Sign in to Sarmiz' })).toBeInTheDocument()

    fireEvent.change(screen.getByLabelText('Mobile number'), {
      target: { value: '۰۹۱۲۳۴۵۶۷۸۹' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Send verification code' }))

    fireEvent.change(screen.getByLabelText('Verification code'), {
      target: { value: '۱۲۳۴۵۶' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Verify and sign in' }))

    expect(screen.getByRole('heading', { name: 'Create your business' })).toBeInTheDocument()
    expect(screen.getByTestId('location')).toHaveTextContent('/panel/kitchen?tab=1#orders')

    fireEvent.change(screen.getByLabelText('Business name'), {
      target: { value: 'Cafe Test' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Create business' }))

    expect(screen.getByRole('heading', { name: 'Cafe Test panel' })).toBeInTheDocument()
    expect(screen.getByText('Your business was created successfully.')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Sign out' }))

    expect(screen.getByRole('heading', { name: 'Sign in to Sarmiz' })).toBeInTheDocument()
  })
})
