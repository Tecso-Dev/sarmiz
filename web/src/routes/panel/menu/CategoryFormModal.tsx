import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import Button from '../../../components/ui/Button'
import Input from '../../../components/ui/Input'
import Modal from '../../../components/ui/Modal'
import { apiErrorTranslationKey, getServerFieldErrors } from '../../../features/menu/fieldErrors'
import { compactLocalizedText, createLocaleValues } from '../../../features/menu/localizedForm'
import type { LocalizedText, MenuCategory } from '../../../features/menu/types'
import { editorLocales, localeDirection, type ContentLocale } from '../../../i18n/locales'

type CategoryFormModalProps = {
  initial?: MenuCategory
  enabledLocales: readonly ContentLocale[]
  onClose: () => void
  onSubmit: (name: LocalizedText) => Promise<void>
}

function CategoryFormModal({ initial, enabledLocales, onClose, onSubmit }: CategoryFormModalProps) {
  const { t } = useTranslation()
  const locales = editorLocales(enabledLocales)
  const [values, setValues] = useState(() => createLocaleValues(initial?.name))
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setFormError(null)

    if (!values.fa.trim()) {
      setFieldErrors({ 'name.fa': t('menuEditor.nameRequired') })
      return
    }

    setFieldErrors({})
    setSubmitting(true)

    try {
      await onSubmit(compactLocalizedText(values, locales))
      onClose()
    } catch (error) {
      const serverFields = getServerFieldErrors(error)

      if (Object.keys(serverFields).length > 0) {
        setFieldErrors(serverFields)
      } else {
        setFormError(t(apiErrorTranslationKey(error), { defaultValue: t('menuEditor.saveFailed') }))
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Modal
      open
      onClose={onClose}
      title={initial ? t('menuEditor.editCategory') : t('menuEditor.addCategory')}
    >
      <form className="flex flex-col gap-4" onSubmit={handleSubmit} noValidate>
        {locales.map((locale) => {
          const localeName = t(`contentLocales.${locale}`)

          return (
            <Input
              key={locale}
              label={t('menuEditor.categoryName', { locale: localeName })}
              value={values[locale]}
              onChange={(event) =>
                setValues((current) => ({ ...current, [locale]: event.target.value }))
              }
              placeholder={t('menuEditor.namePlaceholder')}
              hint={locale === 'fa' ? t('menuEditor.required') : undefined}
              error={
                fieldErrors[`name.${locale}`] ?? (locale === 'fa' ? fieldErrors.name : undefined)
              }
              required={locale === 'fa'}
              disabled={submitting}
              dir={localeDirection(locale)}
              lang={locale}
            />
          )
        })}

        {formError && (
          <p role="alert" className="font-sans text-sm text-error">
            {formError}
          </p>
        )}

        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="secondary" onClick={onClose} disabled={submitting}>
            {t('menuEditor.cancel')}
          </Button>
          <Button type="submit" disabled={submitting}>
            {submitting ? t('menuEditor.saving') : t('menuEditor.save')}
          </Button>
        </div>
      </form>
    </Modal>
  )
}

export default CategoryFormModal
