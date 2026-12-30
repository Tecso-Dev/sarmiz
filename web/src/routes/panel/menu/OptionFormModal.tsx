import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import Button from '../../../components/ui/Button'
import Input from '../../../components/ui/Input'
import Modal from '../../../components/ui/Modal'
import { apiErrorTranslationKey, getServerFieldErrors } from '../../../features/menu/fieldErrors'
import { compactLocalizedText, createLocaleValues } from '../../../features/menu/localizedForm'
import type { MenuOption, OptionDraft } from '../../../features/menu/types'
import { parseTomanInput, tomanToRial } from '../../../lib/money'
import { editorLocales, localeDirection, type ContentLocale } from '../../../i18n/locales'

type OptionFormModalProps = {
  initial?: MenuOption
  enabledLocales: readonly ContentLocale[]
  onClose: () => void
  onSubmit: (draft: OptionDraft) => Promise<void>
}

function OptionFormModal({ initial, enabledLocales, onClose, onSubmit }: OptionFormModalProps) {
  const { t } = useTranslation()
  const locales = editorLocales(enabledLocales)
  const [nameValues, setNameValues] = useState(() => createLocaleValues(initial?.name))
  const [priceDeltaToman, setPriceDeltaToman] = useState(() =>
    initial ? String(initial.priceDeltaRial / 10) : '0',
  )
  const [isAvailable, setIsAvailable] = useState(initial?.isAvailable ?? true)
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setFormError(null)

    const nextErrors: Record<string, string> = {}

    if (!nameValues.fa.trim()) {
      nextErrors['name.fa'] = t('optionEditor.optionNameRequired')
    }

    const parsedToman = parseTomanInput(priceDeltaToman)
    if (parsedToman === null) {
      nextErrors.price_delta_rial = t('optionEditor.priceDeltaInvalid')
    }

    if (Object.keys(nextErrors).length > 0) {
      setFieldErrors(nextErrors)
      return
    }

    if (parsedToman === null) {
      return
    }

    const draft: OptionDraft = {
      name: compactLocalizedText(nameValues, locales),
      priceDeltaRial: tomanToRial(parsedToman),
      isAvailable,
    }

    setFieldErrors({})
    setSubmitting(true)

    try {
      await onSubmit(draft)
      onClose()
    } catch (error) {
      const serverFields = getServerFieldErrors(error)
      const visibleKeys = [
        'price_delta_rial',
        'is_available',
        'name',
        ...locales.map((locale) => `name.${locale}`),
      ]

      if (Object.keys(serverFields).length > 0 && visibleKeys.some((key) => serverFields[key])) {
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
      title={initial ? t('optionEditor.editOption') : t('optionEditor.addOption')}
    >
      <form className="flex flex-col gap-4" onSubmit={handleSubmit} noValidate>
        {locales.map((locale) => (
          <Input
            key={locale}
            label={t('optionEditor.optionName', { locale: t(`contentLocales.${locale}`) })}
            value={nameValues[locale]}
            onChange={(event) =>
              setNameValues((current) => ({
                ...current,
                [locale]: event.target.value,
              }))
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
        ))}

        <Input
          label={t('optionEditor.priceDeltaToman')}
          value={priceDeltaToman}
          onChange={(event) => setPriceDeltaToman(event.target.value)}
          placeholder={t('optionEditor.priceDeltaPlaceholder')}
          hint={t('optionEditor.priceDeltaHint')}
          inputMode="numeric"
          error={fieldErrors.price_delta_rial}
          disabled={submitting}
          dir="ltr"
        />

        <label className="flex min-h-11 cursor-pointer items-center gap-2 font-sans text-sm font-bold text-text">
          <input
            type="checkbox"
            checked={isAvailable}
            onChange={(event) => setIsAvailable(event.target.checked)}
            disabled={submitting}
            className="h-4 w-4 accent-espresso focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso"
          />
          <span>{t('optionEditor.optionAvailable')}</span>
        </label>

        {fieldErrors.is_available && (
          <p role="alert" className="font-sans text-sm text-error">
            {fieldErrors.is_available}
          </p>
        )}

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

export default OptionFormModal
