import { useId, useState, type ChangeEvent } from 'react'
import { useTranslation } from 'react-i18next'
import Button from '../../components/ui/Button'
import { ALLOWED_IMAGE_TYPES, validateImageFile } from './imageValidation'

type ImageUploadFieldProps = {
  value?: string
  upload: (file: File, onProgress: (percent: number) => void) => Promise<{ url: string }>
  onChange: (url: string | undefined) => void
}

function ImageUploadField({ value, upload, onChange }: ImageUploadFieldProps) {
  const { t } = useTranslation()
  const inputId = `image-upload-${useId()}`
  const hintId = `${inputId}-hint`
  const errorId = `${inputId}-error`
  const [errorKey, setErrorKey] = useState<string | null>(null)
  const [progress, setProgress] = useState<number | null>(null)
  const [uploading, setUploading] = useState(false)

  async function handleFileChange(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0]
    if (!file) {
      return
    }

    const validationError = validateImageFile(file)
    if (validationError) {
      setErrorKey(validationError)
      setProgress(null)
      event.target.value = ''
      return
    }

    setErrorKey(null)
    setUploading(true)
    setProgress(0)

    try {
      const result = await upload(file, setProgress)
      onChange(result.url)
    } catch {
      setErrorKey('imageUploadFailed')
    } finally {
      setUploading(false)
      setProgress(null)
      event.target.value = ''
    }
  }

  return (
    <div className="flex flex-col gap-2">
      {value && (
        <div className="flex flex-col gap-2">
          <img
            src={value}
            alt={t('menuEditor.imagePreviewAlt')}
            className="h-32 w-full max-w-xs rounded-lg border border-border object-cover"
          />
          <Button
            variant="secondary"
            size="sm"
            className="self-start"
            onClick={() => onChange(undefined)}
          >
            {t('menuEditor.imageRemove')}
          </Button>
        </div>
      )}

      <label htmlFor={inputId} className="font-sans text-sm font-bold text-text">
        {t('menuEditor.imageChoose')}
      </label>
      <input
        id={inputId}
        type="file"
        accept={ALLOWED_IMAGE_TYPES.join(',')}
        disabled={uploading}
        aria-describedby={[hintId, errorKey ? errorId : undefined].filter(Boolean).join(' ')}
        aria-invalid={errorKey ? true : undefined}
        onChange={handleFileChange}
        className="min-h-11 w-full rounded-lg border border-grey-300 bg-surface px-3 py-2 font-sans text-sm text-text file:me-3 file:min-h-9 file:rounded-md file:border-0 file:bg-grey-100 file:px-3 file:font-sans file:text-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso disabled:cursor-not-allowed disabled:opacity-70"
      />

      <p id={hintId} className="font-sans text-sm text-grey-600">
        {t('menuEditor.imageHint')}
      </p>

      {uploading && progress !== null && (
        <div className="flex flex-col gap-1">
          <div
            role="progressbar"
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={progress}
            aria-label={t('menuEditor.imageUploading', { percent: progress })}
            className="h-2 w-full overflow-hidden rounded-full bg-grey-200"
          >
            <div className="h-full bg-saffron" style={{ width: `${progress}%` }} />
          </div>
          <p role="status" className="font-sans text-sm text-grey-600">
            {t('menuEditor.imageUploading', { percent: progress })}
          </p>
        </div>
      )}

      {errorKey && (
        <p id={errorId} role="alert" className="font-sans text-sm text-error">
          {t(`menuEditor.${errorKey}`)}
        </p>
      )}
    </div>
  )
}

export default ImageUploadField
