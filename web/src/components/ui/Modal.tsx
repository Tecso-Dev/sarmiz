import { useTranslation } from 'react-i18next'
import type { ReactNode } from 'react'
import Dialog from './internal/Dialog'

type ModalProps = {
  open: boolean
  onClose: () => void
  title: string
  children: ReactNode
  closeLabel?: string
  className?: string
}

function Modal({ open, onClose, title, children, closeLabel, className = '' }: ModalProps) {
  const { t } = useTranslation()
  const resolvedCloseLabel = closeLabel ?? t('common.close')

  return (
    <Dialog
      open={open}
      onClose={onClose}
      title={title}
      className={`m-auto max-h-[90vh] w-[calc(100%-2rem)] max-w-lg overflow-y-auto rounded-xl border border-border bg-surface p-0 text-text shadow-xl backdrop:bg-black/40 ${className}`}
    >
      <div className="flex flex-col gap-4 p-6">
        <header className="flex items-center justify-between gap-4">
          <h2 className="font-sans text-lg font-bold" aria-hidden="true">
            {title}
          </h2>

          <button
            type="button"
            data-autofocus
            onClick={onClose}
            className="min-h-11 min-w-11 rounded-lg text-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso"
          >
            {resolvedCloseLabel}
          </button>
        </header>

        <div>{children}</div>
      </div>
    </Dialog>
  )
}

export default Modal
