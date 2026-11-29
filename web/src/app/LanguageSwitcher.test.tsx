import '@testing-library/jest-dom/vitest'
import { createInstance } from 'i18next'
import { I18nextProvider } from 'react-i18next'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import LanguageSwitcher from './LanguageSwitcher'

describe('LanguageSwitcher', () => {
  it('switches between Persian and English', async () => {
    const i18n = createInstance()

    await i18n.init({
      lng: 'fa',
      resources: {
        fa: { translation: {} },
        en: { translation: {} },
      },
    })

    const user = userEvent.setup()

    render(
      <I18nextProvider i18n={i18n}>
        <LanguageSwitcher />
      </I18nextProvider>,
    )

    expect(screen.getByRole('button', { name: 'English' })).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'English' }))

    expect(i18n.language).toBe('en')
    expect(screen.getByRole('button', { name: 'فارسی' })).toBeInTheDocument()
  })
})
