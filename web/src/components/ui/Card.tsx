import type { HTMLAttributes, ReactNode } from 'react'

type CardProps = HTMLAttributes<HTMLDivElement> & {
  children: ReactNode
  as?: 'div' | 'section'
}

function Card({ children, as = 'div', className = '', ...props }: CardProps) {
  const baseStyles = 'rounded-lg border border-border bg-surface p-4'

  const Component = as

  return (
    <Component className={`${baseStyles} ${className}`} {...props}>
      {children}
    </Component>
  )
}

export default Card
