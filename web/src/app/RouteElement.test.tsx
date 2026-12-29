import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { useState } from 'react'
import { MemoryRouter, Route, Routes, useLocation, useNavigate } from 'react-router'
import { afterEach, describe, expect, it } from 'vitest'
import RouteElement from './RouteElement'

function CounterPage() {
  const [count, setCount] = useState(0)
  const location = useLocation()
  const navigate = useNavigate()

  return (
    <main>
      <output data-testid="pathname">{location.pathname}</output>
      <output data-testid="count">{count}</output>
      <button onClick={() => setCount((value) => value + 1)}>Increment</button>
      <button onClick={() => navigate('/panel/b')}>Go to b</button>
    </main>
  )
}

describe('RouteElement', () => {
  afterEach(() => {
    cleanup()
  })

  it('keeps page state when navigating inside /panel/*', () => {
    render(
      <MemoryRouter initialEntries={['/panel/a']}>
        <Routes>
          <Route
            path="/panel/*"
            element={
              <RouteElement>
                <CounterPage />
              </RouteElement>
            }
          />
        </Routes>
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: 'Increment' }))
    expect(screen.getByTestId('count')).toHaveTextContent('1')

    fireEvent.click(screen.getByRole('button', { name: 'Go to b' }))

    expect(screen.getByTestId('pathname')).toHaveTextContent('/panel/b')
    expect(screen.getByTestId('count')).toHaveTextContent('1')
  })
})
