import { useState } from 'react'
import { useLocation, useNavigate } from 'react-router'
import { useAuth } from '../../auth/useAuth'
import PhonePage from './PhonePage'
import OtpPage from './OtpPage'

function LoginPage() {
  const [step, setStep] = useState<'phone' | 'otp'>('phone')
  const { login } = useAuth()
  const location = useLocation()
  const navigate = useNavigate()

  if (step === 'phone') {
    return <PhonePage onContinue={() => setStep('otp')} />
  }

  return (
    <OtpPage
      onVerify={() => {
        login()
        const from = location.state?.from
        navigate(from ? `${from.pathname}${from.search}${from.hash}` : '/panel', {
          replace: true,
        })
      }}
      onResend={() => {
        // Resend will be connected to the API later.
      }}
      onChangePhone={() => setStep('phone')}
    />
  )
}

export default LoginPage
