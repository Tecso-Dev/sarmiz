import { useId, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import Button from '../../../components/ui/Button'
import Input from '../../../components/ui/Input'
import Modal from '../../../components/ui/Modal'
import Textarea from '../../../components/ui/Textarea'
import { apiErrorTranslationKey, getServerFieldErrors } from '../../../features/menu/fieldErrors'
import ImageUploadField from '../../../features/menu/ImageUploadField'
import { compactLocalizedText, createLocaleValues } from '../../../features/menu/localizedForm'
import { parseTomanInput, tomanToRial } from '../../../lib/money'
import {
  ALLERGENS,
  DIET_TAGS,
  MENU_BADGES,
  type Allergen,
  type DietTag,
  type MenuBadge,
} from '../../../features/menu/taxonomy'
import type { MenuCategory, MenuItem, MenuItemDraft } from '../../../features/menu/types'
import {
  editorLocales,
  localeDirection,
  resolveLocalizedText,
  type ContentLocale,
} from '../../../i18n/locales'

type ItemFormModalProps = {
  initial?: MenuItem
  categories: readonly MenuCategory[]
  enabledLocales: readonly ContentLocale[]
  defaultCategoryId?: string
  uploadImage: (file: File, onProgress: (percent: number) => void) => Promise<{ url: string }>
  onClose: () => void
  onSubmit: (draft: MenuItemDraft) => Promise<void>
}

type TaxonomyFieldProps<T extends string> = {
  legend: string
  labelFor: (value: T) => string
  values: readonly T[]
  selected: readonly T[]
  onToggle: (value: T) => void
}

function TaxonomyField<T extends string>({
  legend,
  labelFor,
  values,
  selected,
  onToggle,
}: TaxonomyFieldProps<T>) {
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="font-sans text-sm font-bold text-text">{legend}</legend>
      <div className="flex flex-wrap gap-2">
        {values.map((value) => (
          <label
            key={value}
            className="flex min-h-11 cursor-pointer items-center gap-2 rounded-lg border border-grey-300 bg-surface px-3 py-2 font-sans text-sm text-text focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-espresso"
          >
            <input
              type="checkbox"
              checked={selected.includes(value)}
              onChange={() => onToggle(value)}
              className="h-4 w-4 accent-espresso focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso"
            />
            <span>{labelFor(value)}</span>
          </label>
        ))}
      </div>
    </fieldset>
  )
}

function toggleValue<T>(values: readonly T[], value: T): T[] {
  return values.includes(value) ? values.filter((current) => current !== value) : [...values, value]
}

function ItemFormModal({
  initial,
  categories,
  enabledLocales,
  defaultCategoryId,
  uploadImage,
  onClose,
  onSubmit,
}: ItemFormModalProps) {
  const { t, i18n } = useTranslation()
  const categorySelectId = `item-category-${useId()}`
  const locales = editorLocales(enabledLocales)
  const [activeLocale, setActiveLocale] = useState<ContentLocale>('fa')
  const [nameValues, setNameValues] = useState(() => createLocaleValues(initial?.name))
  const [descriptionValues, setDescriptionValues] = useState(() =>
    createLocaleValues(initial?.description),
  )
  const [priceToman, setPriceToman] = useState(() =>
    initial ? String(initial.priceRial / 10) : '',
  )
  const [categoryId, setCategoryId] = useState(
    () => initial?.categoryId ?? defaultCategoryId ?? categories[0]?.id ?? '',
  )
  const [isAvailable, setIsAvailable] = useState(initial?.isAvailable ?? true)
  const [badges, setBadges] = useState<MenuBadge[]>(() => [...(initial?.badges ?? [])])
  const [dietTags, setDietTags] = useState<DietTag[]>(() => [...(initial?.dietTags ?? [])])
  const [allergens, setAllergens] = useState<Allergen[]>(() => [...(initial?.allergens ?? [])])
  const [mediaUrl, setMediaUrl] = useState<string | undefined>(initial?.mediaUrl)
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  function focusFirstErrorLocale(errors: Record<string, string>) {
    const errorLocale = locales.find(
      (locale) => errors[`name.${locale}`] || errors[`description.${locale}`],
    )

    if (errorLocale) {
      setActiveLocale(errorLocale)
    }
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setFormError(null)

    const nextErrors: Record<string, string> = {}

    if (!nameValues.fa.trim()) {
      nextErrors['name.fa'] = t('menuEditor.nameRequired')
    }

    const parsedToman = parseTomanInput(priceToman)
    if (parsedToman === null) {
      nextErrors.price_rial = t('menuEditor.priceInvalid')
    }

    if (Object.keys(nextErrors).length > 0) {
      setFieldErrors(nextErrors)
      focusFirstErrorLocale(nextErrors)
      return
    }

    if (parsedToman === null) {
      return
    }

    const priceRial = tomanToRial(parsedToman)
    const draft: MenuItemDraft = {
      categoryId,
      name: compactLocalizedText(nameValues, locales),
      description: compactLocalizedText(descriptionValues, locales),
      priceRial,
      mediaUrl,
      isAvailable,
      badges,
      dietTags,
      allergens,
    }

    setFieldErrors({})
    setSubmitting(true)

    try {
      await onSubmit(draft)
      onClose()
    } catch (error) {
      const serverFields = getServerFieldErrors(error)

      if (Object.keys(serverFields).length > 0) {
        setFieldErrors(serverFields)
        focusFirstErrorLocale(serverFields)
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
      title={initial ? t('menuEditor.editItem') : t('menuEditor.addItem')}
    >
      <form className="flex flex-col gap-4" onSubmit={handleSubmit} noValidate>
        <div className="flex flex-col gap-2">
          <div
            role="tablist"
            aria-label={t('menuEditor.localeTabs')}
            className="flex flex-wrap gap-2"
          >
            {locales.map((locale) => {
              const selected = activeLocale === locale

              return (
                <button
                  key={locale}
                  id={`item-tab-${locale}`}
                  type="button"
                  role="tab"
                  aria-selected={selected}
                  aria-controls={`item-panel-${locale}`}
                  onClick={() => setActiveLocale(locale)}
                  className={`flex min-h-11 items-center gap-2 rounded-lg border px-3 py-2 font-sans text-sm font-bold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso ${
                    selected
                      ? 'border-espresso bg-espresso text-cream'
                      : 'border-grey-300 bg-surface text-text hover:bg-grey-100'
                  }`}
                >
                  <span>{t(`contentLocales.${locale}`)}</span>
                  {locale === 'fa' && (
                    <span className="text-xs font-normal">{t('menuEditor.required')}</span>
                  )}
                </button>
              )
            })}
          </div>

          {locales.map((locale) => {
            const localeName = t(`contentLocales.${locale}`)
            const active = activeLocale === locale

            return (
              <div
                key={locale}
                id={`item-panel-${locale}`}
                role="tabpanel"
                aria-labelledby={`item-tab-${locale}`}
                hidden={!active}
                className="flex flex-col gap-4"
              >
                <Input
                  label={t('menuEditor.nameForLocale', { locale: localeName })}
                  value={nameValues[locale]}
                  onChange={(event) =>
                    setNameValues((current) => ({
                      ...current,
                      [locale]: event.target.value,
                    }))
                  }
                  placeholder={t('menuEditor.namePlaceholder')}
                  error={
                    fieldErrors[`name.${locale}`] ??
                    (locale === 'fa' ? fieldErrors.name : undefined)
                  }
                  required={locale === 'fa'}
                  disabled={submitting}
                  dir={localeDirection(locale)}
                  lang={locale}
                />

                <Textarea
                  label={t('menuEditor.descriptionForLocale', { locale: localeName })}
                  value={descriptionValues[locale]}
                  onChange={(event) =>
                    setDescriptionValues((current) => ({
                      ...current,
                      [locale]: event.target.value,
                    }))
                  }
                  placeholder={t('menuEditor.descriptionPlaceholder')}
                  error={fieldErrors[`description.${locale}`]}
                  disabled={submitting}
                  dir={localeDirection(locale)}
                  lang={locale}
                />
              </div>
            )
          })}
        </div>

        <Input
          label={t('menuEditor.priceToman')}
          value={priceToman}
          onChange={(event) => setPriceToman(event.target.value)}
          placeholder={t('menuEditor.pricePlaceholder')}
          inputMode="numeric"
          error={fieldErrors.price_rial ?? fieldErrors.price_toman}
          disabled={submitting}
          dir="ltr"
        />

        <div className="flex flex-col gap-1.5">
          <label htmlFor={categorySelectId} className="font-sans text-sm font-bold text-text">
            {t('menuEditor.category')}
          </label>
          <select
            id={categorySelectId}
            value={categoryId}
            onChange={(event) => setCategoryId(event.target.value)}
            disabled={submitting || categories.length === 0}
            aria-invalid={fieldErrors.category_id ? true : undefined}
            className="min-h-11 w-full rounded-lg border border-grey-300 bg-surface px-3 py-2 font-sans text-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso disabled:cursor-not-allowed disabled:bg-grey-100 disabled:opacity-70"
          >
            {categories.map((category) => (
              <option key={category.id} value={category.id}>
                {resolveLocalizedText(category.name, i18n.language)}
              </option>
            ))}
          </select>
          {fieldErrors.category_id && (
            <p role="alert" className="font-sans text-sm text-error">
              {fieldErrors.category_id}
            </p>
          )}
        </div>

        <label className="flex min-h-11 cursor-pointer items-center gap-2 font-sans text-sm font-bold text-text">
          <input
            type="checkbox"
            checked={isAvailable}
            onChange={(event) => setIsAvailable(event.target.checked)}
            disabled={submitting}
            className="h-4 w-4 accent-espresso focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso"
          />
          <span>{t('menuEditor.isAvailable')}</span>
        </label>

        <TaxonomyField
          legend={t('menuEditor.badges')}
          labelFor={(value) => t(`menuTaxonomy.badges.${value}`)}
          values={MENU_BADGES}
          selected={badges}
          onToggle={(value) => setBadges((current) => toggleValue(current, value))}
        />

        <TaxonomyField
          legend={t('menuEditor.dietTags')}
          labelFor={(value) => t(`menuTaxonomy.dietTags.${value}`)}
          values={DIET_TAGS}
          selected={dietTags}
          onToggle={(value) => setDietTags((current) => toggleValue(current, value))}
        />

        <TaxonomyField
          legend={t('menuEditor.allergens')}
          labelFor={(value) => t(`menuTaxonomy.allergens.${value}`)}
          values={ALLERGENS}
          selected={allergens}
          onToggle={(value) => setAllergens((current) => toggleValue(current, value))}
        />

        <ImageUploadField value={mediaUrl} upload={uploadImage} onChange={setMediaUrl} />

        {formError && (
          <p role="alert" className="font-sans text-sm text-error">
            {formError}
          </p>
        )}

        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="secondary" onClick={onClose} disabled={submitting}>
            {t('menuEditor.cancel')}
          </Button>
          <Button type="submit" disabled={submitting || categories.length === 0}>
            {submitting ? t('menuEditor.saving') : t('menuEditor.save')}
          </Button>
        </div>
      </form>
    </Modal>
  )
}

export default ItemFormModal
