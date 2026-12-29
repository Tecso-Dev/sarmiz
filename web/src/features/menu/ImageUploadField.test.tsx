import { useState } from 'react'
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import i18n from '../../i18n/config'
import ImageUploadField from './ImageUploadField'

function ImageUploadHarness({
  upload,
  onChange,
}: {
  upload: (file: File, onProgress: (percent: number) => void) => Promise<{ url: string }>
  onChange: (url: string | undefined) => void
}) {
  const [value, setValue] = useState<string | undefined>()

  return (
    <ImageUploadField
      value={value}
      upload={upload}
      onChange={(url) => {
        setValue(url)
        onChange(url)
      }}
    />
  )
}

describe('ImageUploadField', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })

  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('fa')
  })

  it('rejects an image larger than 5 MB before uploading', () => {
    const upload = vi.fn(async () => ({ url: '/preview.jpg' }))
    render(<ImageUploadField upload={upload} onChange={vi.fn()} />)

    const file = new File([new Uint8Array(5 * 1024 * 1024 + 1)], 'large.jpg', {
      type: 'image/jpeg',
    })
    fireEvent.change(screen.getByLabelText('Choose image'), {
      target: { files: [file] },
    })

    expect(screen.getByRole('alert')).toHaveTextContent('The image is larger than 5 MB.')
    expect(upload).not.toHaveBeenCalled()
  })

  it('shows upload progress and then the preview', async () => {
    let uploadProgress: ((percent: number) => void) | undefined
    let resolveUpload: ((value: { url: string }) => void) | undefined
    const upload = vi.fn(
      (_file: File, onProgress: (percent: number) => void) =>
        new Promise<{ url: string }>((resolve) => {
          uploadProgress = onProgress
          resolveUpload = resolve
        }),
    )
    const onChange = vi.fn()
    render(<ImageUploadHarness upload={upload} onChange={onChange} />)

    const file = new File(['image'], 'meal.png', { type: 'image/png' })
    fireEvent.change(screen.getByLabelText('Choose image'), {
      target: { files: [file] },
    })

    expect(await screen.findByRole('progressbar')).toHaveAttribute('aria-valuenow', '0')

    act(() => uploadProgress?.(40))
    expect(screen.getByText('Uploading image: 40%')).toBeInTheDocument()

    await act(async () => {
      resolveUpload?.({ url: '/preview.png' })
    })

    expect(await screen.findByRole('img', { name: 'Item image preview' })).toHaveAttribute(
      'src',
      '/preview.png',
    )
    expect(onChange).toHaveBeenCalledWith('/preview.png')
  })

  it('shows an error when the upload fails', async () => {
    const upload = vi.fn(async () => {
      throw new Error('network')
    })
    render(<ImageUploadField upload={upload} onChange={vi.fn()} />)

    const file = new File(['image'], 'meal.webp', { type: 'image/webp' })
    fireEvent.change(screen.getByLabelText('Choose image'), {
      target: { files: [file] },
    })

    await waitFor(() =>
      expect(screen.getByRole('alert')).toHaveTextContent('Could not upload the image. Try again.'),
    )
  })
})
