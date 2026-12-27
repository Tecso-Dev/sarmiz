import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import Button from '../../components/ui/Button'
import Input from '../../components/ui/Input'

type OtpPageProps = {
  onVerify: (code: string) => void
  onResend: () => void
  onChangePhone: () => void
}

function OtpPage({ onVerify, onResend, onChangePhone }: OtpPageProps) {
  const { t } = useTranslation()
  const [code, setCode] = useState('')
  const [hasError, setHasError] = useState(false)
  const [seconds, setSeconds] = useState(60)

  useEffect(() => {
    if (seconds === 0) return

    const timer = window.setTimeout(() => setSeconds((value) => value - 1), 1000)
    return () => window.clearTimeout(timer)
  }, [seconds])

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    const digits = code
      .replace(/[۰-۹]/g, (digit) => String('۰۱۲۳۴۵۶۷۸۹'.indexOf(digit)))
      .replace(/[٠-٩]/g, (digit) => String('٠١٢٣٤٥٦٧٨٩'.indexOf(digit)))

    if (!/^\d{6}$/.test(digits)) {
      setHasError(true)
      return
    }

    setHasError(false)
    onVerify(digits)
  }

  function handleResend() {
    if (seconds > 0) return

    onResend()
    setSeconds(60)
  }

  return (
    <main className="mx-auto max-w-md p-4">
      <h1 className="text-2xl font-bold">{t('auth.otpTitle')}</h1>
      <p className="mt-2">{t('auth.otpDescription')}</p>

      <form className="mt-6 flex flex-col gap-4" onSubmit={handleSubmit} noValidate>
        <Input
          label={t('auth.otpLabel')}
          placeholder={t('auth.otpPlaceholder')}
          error={hasError ? t('auth.invalidOtp') : undefined}
          inputMode="numeric"
          autoComplete="one-time-code"
          dir="ltr"
          value={code}
          onChange={(event) => {
            setCode(event.target.value)
            setHasError(false)
          }}
        />

        <Button type="submit">{t('auth.verify')}</Button>

        <Button variant="secondary" disabled={seconds > 0} onClick={handleResend}>
          {seconds > 0 ? t('auth.resendCountdown', { seconds }) : t('auth.resendCode')}
        </Button>

        <Button variant="secondary" onClick={onChangePhone}>
          {t('auth.changePhone')}
        </Button>
      </form>
    </main>
  )
}

export default OtpPage
