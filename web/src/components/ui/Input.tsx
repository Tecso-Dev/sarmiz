import { useId, type InputHTMLAttributes } from 'react'

type InputProps = InputHTMLAttributes<HTMLInputElement> & {
  label: string
  hint?: string
  error?: string
}

function Input({
  label,
  hint,
  error,
  id,
  className = '',
  type = 'text',
  disabled = false,
  ...props
}: InputProps) {
  const reactId = useId()
  const generatedId = id ?? `input-${reactId}`
  const hintId = hint ? `${generatedId}-hint` : undefined
  const errorId = error ? `${generatedId}-error` : undefined

  const describedBy = [hintId, errorId].filter(Boolean).join(' ') || undefined

  const baseStyles =
    'min-h-11 w-full rounded-lg border bg-surface px-3 py-2 font-sans text-text placeholder:text-grey-500 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso disabled:cursor-not-allowed disabled:bg-grey-100 disabled:opacity-70'

  const borderStyles = error ? 'border-error' : 'border-grey-300'

  return (
    <div className="flex w-full flex-col gap-1.5">
      <label htmlFor={generatedId} className="font-sans text-sm font-bold text-text">
        {label}
      </label>

      <input
        {...props}
        id={generatedId}
        type={type}
        disabled={disabled}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy}
        className={`${baseStyles} ${borderStyles} ${className}`}
      />

      {hint && !error && (
        <p id={hintId} className="font-sans text-sm text-grey-600">
          {hint}
        </p>
      )}

      {error && (
        <p id={errorId} className="font-sans text-sm text-error" role="alert">
          {error}
        </p>
      )}
    </div>
  )
}

export default Input
