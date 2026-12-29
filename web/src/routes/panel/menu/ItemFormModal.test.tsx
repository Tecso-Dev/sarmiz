import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../api/ApiError'
import { createMenuSeed } from '../../../features/menu/mockRepository'
import i18n from '../../../i18n/config'
import ItemFormModal from './ItemFormModal'

describe('ItemFormModal', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })

  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('fa')
  })

  function renderForm(onSubmit = vi.fn(async () => {})) {
    const seed = createMenuSeed()

    render(
      <ItemFormModal
        categories={seed.categories}
        enabledLocales={seed.enabledLocales}
        uploadImage={vi.fn(async () => ({ url: '/image.jpg' }))}
        onClose={vi.fn()}
        onSubmit={onSubmit}
      />,
    )

    return onSubmit
  }

  it('labels the allowed taxonomy values in Persian', async () => {
    await i18n.changeLanguage('fa')
    renderForm()

    for (const label of [
      'محبوب',
      'جدید',
      'انتخاب سرآشپز',
      'گیاه‌خواری',
      'وگان',
      'بدون گلوتن',
      'بدون شکر',
      'تند',
      'بدون کافئین',
      'گلوتن',
      'لبنیات',
      'تخم‌مرغ',
      'مغزها',
      'بادام‌زمینی',
      'سویا',
      'کنجد',
      'ماهی',
      'صدف',
    ]) {
      expect(screen.getByLabelText(label)).toBeInTheDocument()
    }
  })

  it('requires the Persian name before submitting', () => {
    const onSubmit = renderForm()

    fireEvent.change(screen.getByLabelText('Price (Toman)'), {
      target: { value: '120000' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(screen.getByText('Enter the Persian name.')).toBeInTheDocument()
    expect(screen.getByLabelText('Name (Persian)')).toHaveAttribute('aria-invalid', 'true')
    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('shows validation_failed errors next to the matching field', async () => {
    const onSubmit = vi.fn(async () => {
      throw new ApiError(
        {
          error: {
            code: 'validation_failed',
            message: 'invalid item',
            fields: { price_rial: 'must be zero or more' },
          },
        },
        400,
      )
    })
    renderForm(onSubmit)

    fireEvent.change(screen.getByLabelText('Name (Persian)'), {
      target: { value: 'قهوه' },
    })
    fireEvent.change(screen.getByLabelText('Price (Toman)'), {
      target: { value: '120000' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(await screen.findByText('must be zero or more')).toBeInTheDocument()
    expect(screen.getByLabelText('Price (Toman)')).toHaveAttribute('aria-invalid', 'true')
  })
})
