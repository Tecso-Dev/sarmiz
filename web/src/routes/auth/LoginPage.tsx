import { useState } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router'
import { useAuth } from '../../auth/useAuth'
import { loginReturnPath } from '../../auth/returnTo'
import PhonePage from './PhonePage'
import OtpPage from './OtpPage'

function LoginPage() {
  const [step, setStep] = useState<'phone' | 'otp'>('phone')
  const { isAuthenticated, login } = useAuth()
  const location = useLocation()
  const navigate = useNavigate()
  const returnPath = loginReturnPath(location.state)

  if (isAuthenticated) {
    return <Navigate to={returnPath} replace />
  }

  if (step === 'phone') {
    return <PhonePage onContinue={() => setStep('otp')} />
  }

  return (
    <OtpPage
      onVerify={() => {
        login()
        navigate(returnPath, { replace: true })
      }}
      onResend={() => {
        // Resend will be connected to the API later.
      }}
      onChangePhone={() => setStep('phone')}
    />
  )
}

export default LoginPage
