import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import Button from '../../components/ui/Button'
import Input from '../../components/ui/Input'

type PhonePageProps = {
  onContinue: (phone: string) => void
}

function normalizePhone(value: string): string | null {
  const digits = value
    .trim()
    .replace(/[۰-۹]/g, (digit) => String('۰۱۲۳۴۵۶۷۸۹'.indexOf(digit)))
    .replace(/[٠-٩]/g, (digit) => String('٠١٢٣٤٥٦٧٨٩'.indexOf(digit)))

  if (/^09\d{9}$/.test(digits)) {
    return `+98${digits.slice(1)}`
  }

  if (/^\+989\d{9}$/.test(digits)) {
    return digits
  }

  return null
}

function PhonePage({ onContinue }: PhonePageProps) {
  const { t } = useTranslation()
  const [phone, setPhone] = useState('')
  const [hasError, setHasError] = useState(false)

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    const normalized = normalizePhone(phone)

    if (!normalized) {
      setHasError(true)
      return
    }

    setHasError(false)
    onContinue(normalized)
  }

  return (
    <main className="mx-auto max-w-md p-4">
      <h1 className="text-2xl font-bold">{t('auth.loginTitle')}</h1>
      <p className="mt-2">{t('auth.loginDescription')}</p>

      <form className="mt-6 flex flex-col gap-4" onSubmit={handleSubmit} noValidate>
        <Input
          label={t('auth.phoneLabel')}
          placeholder={t('auth.phonePlaceholder')}
          hint={t('auth.phoneHint')}
          error={hasError ? t('auth.invalidPhone') : undefined}
          type="tel"
          autoComplete="tel"
          dir="ltr"
          value={phone}
          onChange={(event) => {
            setPhone(event.target.value)
            setHasError(false)
          }}
        />

        <Button type="submit">{t('auth.sendCode')}</Button>
      </form>
    </main>
  )
}

export default PhonePage
