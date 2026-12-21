import { useTranslation } from 'react-i18next'
import type { ReactNode } from 'react'
import Dialog from './internal/Dialog'

type SheetProps = {
  open: boolean
  onClose: () => void
  title: string
  children: ReactNode
  closeLabel?: string
}

function Sheet({ open, onClose, title, children, closeLabel }: SheetProps) {
  const { t } = useTranslation()
  const resolvedCloseLabel = closeLabel ?? t('common.close')

  return (
    <Dialog
      open={open}
      onClose={onClose}
      title={title}
      className="fixed inset-y-0 inset-e-0 m-0 h-full max-h-full w-full max-w-md border-0 bg-surface p-0 text-text shadow-xl backdrop:bg-black/40"
    >
      <div className="flex h-full flex-col gap-4 overflow-y-auto p-4">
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

export default Sheet
