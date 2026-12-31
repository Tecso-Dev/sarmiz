import { cleanup, render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter, Route, Routes, useNavigate } from 'react-router'
import { afterEach, describe, expect, it } from 'vitest'
import { AuthProvider } from './AuthContext'
import { useAuth } from './useAuth'
import RequireAuth from './RequireAuth'

function TestLogin() {
  const { login } = useAuth()
  const navigate = useNavigate()

  return (
    <button
      onClick={() => {
        login()
        navigate('/panel')
      }}
    >
      Login
    </button>
  )
}

describe('RequireAuth', () => {
  afterEach(() => {
    cleanup()
  })

  it('redirects unauthenticated users to login', () => {
    render(
      <AuthProvider>
        <MemoryRouter initialEntries={['/panel']}>
          <Routes>
            <Route
              path="/panel"
              element={
                <RequireAuth>
                  <div>Panel</div>
                </RequireAuth>
              }
            />
            <Route path="/login" element={<div>Login</div>} />
          </Routes>
        </MemoryRouter>
      </AuthProvider>,
    )

    expect(screen.getByText('Login')).toBeInTheDocument()
    expect(screen.queryByText('Panel')).not.toBeInTheDocument()
  })

  it('allows authenticated users to see the panel', () => {
    render(
      <AuthProvider>
        <MemoryRouter initialEntries={['/panel']}>
          <Routes>
            <Route
              path="/panel"
              element={
                <RequireAuth>
                  <div>Panel</div>
                </RequireAuth>
              }
            />
            <Route path="/login" element={<TestLogin />} />
          </Routes>
        </MemoryRouter>
      </AuthProvider>,
    )

    fireEvent.click(screen.getByRole('button', { name: 'Login' }))

    expect(screen.getByText('Panel')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Login' })).not.toBeInTheDocument()
  })
})
