import { Component, type ErrorInfo, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import Button from '../components/ui/Button'
import { reloadPage } from '../lib/reloadPage'
import { reportError } from '../lib/reportError'

type ErrorBoundaryProps = {
  children: ReactNode
  resetKey?: string
}

type ErrorBoundaryState = {
  hasError: boolean
}

function ErrorFallback({ onRetry }: { onRetry: () => void }) {
  const { t } = useTranslation()

  return (
    <main className="mx-auto flex max-w-md flex-col gap-4 p-4" role="alert">
      <h1 className="text-2xl font-bold">{t('errors.title')}</h1>
      <p>{t('errors.description')}</p>
      <Button onClick={onRetry}>{t('errors.retry')}</Button>
    </main>
  )
}

class ErrorBoundary extends Component<ErrorBoundaryProps, ErrorBoundaryState> {
  state: ErrorBoundaryState = { hasError: false }

  static getDerivedStateFromError(): ErrorBoundaryState {
    return { hasError: true }
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    reportError(error, { componentStack: info.componentStack ?? '' })
  }

  componentDidUpdate(previous: ErrorBoundaryProps) {
    if (this.state.hasError && previous.resetKey !== this.props.resetKey) {
      this.setState({ hasError: false })
    }
  }

  handleRetry = () => {
    reloadPage()
  }

  render() {
    if (this.state.hasError) {
      return <ErrorFallback onRetry={this.handleRetry} />
    }

    return this.props.children
  }
}

export default ErrorBoundary
