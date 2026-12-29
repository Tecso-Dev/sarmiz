import { describe, expect, it } from 'vitest'
import { MAX_IMAGE_BYTES, validateImageFile } from './imageValidation'

describe('validateImageFile', () => {
  it.each(['image/jpeg', 'image/png', 'image/webp'])('accepts %s up to 5 MB', (type) => {
    expect(validateImageFile({ size: MAX_IMAGE_BYTES, type })).toBeNull()
  })

  it('rejects files larger than 5 MB before upload', () => {
    expect(validateImageFile({ size: MAX_IMAGE_BYTES + 1, type: 'image/jpeg' })).toBe(
      'imageTooLarge',
    )
  })

  it('rejects types other than JPEG, PNG and WebP', () => {
    expect(validateImageFile({ size: 100, type: 'image/gif' })).toBe('imageInvalidType')
  })
})
