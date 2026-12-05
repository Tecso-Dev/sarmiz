import { createInstance } from 'i18next'
import { I18nextProvider } from 'react-i18next'
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import en from '../i18n/en.json'
import { Loading } from './routeComponents'

describe('Loading', () => {
  it('renders the loading text in English', async () => {
    const i18n = createInstance()

    await i18n.init({
      lng: 'en',
      resources: {
        en: { translation: en },
      },
    })

    render(
      <I18nextProvider i18n={i18n}>
        <Loading />
      </I18nextProvider>,
    )

    expect(screen.getByText('Loading...')).toBeInTheDocument()
  })
})
