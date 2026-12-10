import type { ReactNode } from 'react'

type EmptyStateProps = {
  title: string
  description?: string
  action?: ReactNode
  className?: string
}

function EmptyState({ title, description, action, className = '' }: EmptyStateProps) {
  return (
    <section
      className={`flex flex-col items-center justify-center gap-3 rounded-lg border border-dashed border-grey-300 bg-surface p-8 text-center ${className}`}
    >
      <h2 className="font-sans text-lg font-bold text-heading">{title}</h2>

      {description && <p className="max-w-md font-sans text-sm text-grey-600">{description}</p>}

      {action && <div className="mt-2">{action}</div>}
    </section>
  )
}

export default EmptyState
