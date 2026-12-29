export const MAX_IMAGE_BYTES = 5 * 1024 * 1024
export const ALLOWED_IMAGE_TYPES = ['image/jpeg', 'image/png', 'image/webp'] as const

export type ImageValidationError = 'imageTooLarge' | 'imageInvalidType'

export function validateImageFile(file: Pick<File, 'size' | 'type'>): ImageValidationError | null {
  if (file.size > MAX_IMAGE_BYTES) {
    return 'imageTooLarge'
  }

  if (!(ALLOWED_IMAGE_TYPES as readonly string[]).includes(file.type)) {
    return 'imageInvalidType'
  }

  return null
}
