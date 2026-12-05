import { cleanup, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import fa from '../i18n/fa.json'
import i18n from '../i18n/config'
import { Loading } from './routeComponents'

describe('Loading', () => {
  beforeEach(async () => {
    await waitFor(() => {
      expect(i18n.isInitialized).toBe(true)
    })
  })

  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('fa')
  })

  it('shows the English text and no Persian when the language is English', async () => {
    await i18n.changeLanguage('en')

    render(<Loading />)

    const message = screen.getByText('Loading...')

    expect(message).toBeInTheDocument()
    expect(message.textContent).not.toMatch(/[؀-ۿ]/)
  })

  it('shows the Persian text when the language is Persian', async () => {
    await i18n.changeLanguage('fa')

    render(<Loading />)

    expect(screen.getByText(fa.loading)).toBeInTheDocument()
  })
})
