import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import Button from '../../../components/ui/Button'
import Input from '../../../components/ui/Input'
import Modal from '../../../components/ui/Modal'
import { apiErrorTranslationKey, getServerFieldErrors } from '../../../features/menu/fieldErrors'
import { compactLocalizedText, createLocaleValues } from '../../../features/menu/localizedForm'
import {
  describeSelectionRule,
  validateOptionGroupLimits,
  type OptionGroupLimitErrorCode,
} from '../../../features/menu/optionsRules'
import { useRuleText } from '../../../features/menu/useRuleText'
import type { OptionGroup, OptionGroupDraft } from '../../../features/menu/types'
import { editorLocales, localeDirection, type ContentLocale } from '../../../i18n/locales'

type OptionGroupFormModalProps = {
  initial?: OptionGroup
  enabledLocales: readonly ContentLocale[]
  onClose: () => void
  onSubmit: (draft: OptionGroupDraft) => Promise<void>
}

const LIMIT_ERROR_KEYS: Record<
  OptionGroupLimitErrorCode,
  | 'optionEditor.minInvalid'
  | 'optionEditor.maxInvalid'
  | 'optionEditor.maxTooSmall'
  | 'optionEditor.minGreaterThanMax'
> = {
  minInvalid: 'optionEditor.minInvalid',
  maxInvalid: 'optionEditor.maxInvalid',
  maxTooSmall: 'optionEditor.maxTooSmall',
  minGreaterThanMax: 'optionEditor.minGreaterThanMax',
}

function OptionGroupFormModal({
  initial,
  enabledLocales,
  onClose,
  onSubmit,
}: OptionGroupFormModalProps) {
  const { t, i18n } = useTranslation()
  const ruleText = useRuleText()
  const locales = editorLocales(enabledLocales)
  const [nameValues, setNameValues] = useState(() => createLocaleValues(initial?.name))
  const [minSelect, setMinSelect] = useState(() => (initial ? String(initial.minSelect) : '1'))
  const [maxSelect, setMaxSelect] = useState(() => (initial ? String(initial.maxSelect) : '1'))
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  const currentLimits = validateOptionGroupLimits({ minSelect, maxSelect })
  const liveRule = currentLimits.ok
    ? describeSelectionRule(
        currentLimits.value.minSelect,
        currentLimits.value.maxSelect,
        i18n.language,
      )
    : null

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setFormError(null)

    const nextErrors: Record<string, string> = {}

    if (!nameValues.fa.trim()) {
      nextErrors['name.fa'] = t('optionEditor.groupNameRequired')
    }

    const limits = validateOptionGroupLimits({ minSelect, maxSelect })
    if (!limits.ok) {
      if (limits.errors.minSelect) {
        nextErrors.min_select = t(LIMIT_ERROR_KEYS[limits.errors.minSelect])
      }
      if (limits.errors.maxSelect) {
        nextErrors.max_select = t(LIMIT_ERROR_KEYS[limits.errors.maxSelect])
      }
    }

    if (Object.keys(nextErrors).length > 0) {
      setFieldErrors(nextErrors)
      return
    }

    if (!limits.ok) {
      return
    }

    setFieldErrors({})
    setSubmitting(true)

    try {
      await onSubmit({
        name: compactLocalizedText(nameValues, locales),
        minSelect: limits.value.minSelect,
        maxSelect: limits.value.maxSelect,
      })
      onClose()
    } catch (error) {
      const serverFields = getServerFieldErrors(error)
      const visibleKeys = [
        'min_select',
        'max_select',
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
      title={initial ? t('optionEditor.editGroup') : t('optionEditor.addGroup')}
    >
      <form className="flex flex-col gap-4" onSubmit={handleSubmit} noValidate>
        {locales.map((locale) => (
          <Input
            key={locale}
            label={t('optionEditor.groupName', { locale: t(`contentLocales.${locale}`) })}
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

        <div className="grid gap-3 sm:grid-cols-2">
          <Input
            label={t('optionEditor.minSelect')}
            value={minSelect}
            onChange={(event) => setMinSelect(event.target.value)}
            hint={t('optionEditor.minSelectHint')}
            error={fieldErrors.min_select}
            inputMode="numeric"
            disabled={submitting}
            dir="ltr"
          />

          <Input
            label={t('optionEditor.maxSelect')}
            value={maxSelect}
            onChange={(event) => setMaxSelect(event.target.value)}
            hint={t('optionEditor.maxSelectHint')}
            error={fieldErrors.max_select}
            inputMode="numeric"
            disabled={submitting}
            dir="ltr"
          />
        </div>

        {liveRule && (
          <p className="font-sans text-sm text-grey-600">
            {t('optionEditor.ruleSummary', { rule: ruleText(liveRule) })}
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

export default OptionGroupFormModal
