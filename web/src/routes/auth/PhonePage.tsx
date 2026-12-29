import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import Button from '../../components/ui/Button'
import Input from '../../components/ui/Input'
import { normalizeIranianMobile } from '../../auth/phone'

type PhonePageProps = {
  onContinue: (phone: string) => void
}

function PhonePage({ onContinue }: PhonePageProps) {
  const { t } = useTranslation()
  const [phone, setPhone] = useState('')
  const [hasError, setHasError] = useState(false)

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    const normalized = normalizeIranianMobile(phone)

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
