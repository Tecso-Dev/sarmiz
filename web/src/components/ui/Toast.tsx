import { useTranslation } from 'react-i18next'
import type { HTMLAttributes } from 'react'

type ToastProps = HTMLAttributes<HTMLDivElement> & {
  message: string
  variant?: 'success' | 'error' | 'warning' | 'info'
  onClose?: () => void
  closeLabel?: string
}

function Toast({
  message,
  variant = 'info',
  onClose,
  closeLabel,
  className = '',
  ...props
}: ToastProps) {
  const { t } = useTranslation()
  const resolvedCloseLabel = closeLabel ?? t('common.closeMessage')

  const variants = {
    success: 'border-success text-success',
    error: 'border-error text-error',
    warning: 'border-warning text-warning',
    info: 'border-grey-500 text-text',
  }

  const role = variant === 'error' ? 'alert' : 'status'

  return (
    <div
      role={role}
      className={`flex items-center justify-between gap-4 rounded-lg border bg-surface p-4 font-sans ${variants[variant]} ${className}`}
      {...props}
    >
      <p>{message}</p>

      {onClose && (
        <button
          type="button"
          onClick={onClose}
          aria-label={resolvedCloseLabel}
          className="min-h-11 min-w-11 shrink-0 rounded-lg text-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso"
        >
          ×
        </button>
      )}
    </div>
  )
}

export default Toast
