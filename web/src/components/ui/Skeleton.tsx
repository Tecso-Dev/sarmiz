import type { CSSProperties } from 'react'

type SkeletonProps = {
  width?: string
  height?: string
  shape?: 'rectangle' | 'circle'
  className?: string
}

function Skeleton({ width, height, shape = 'rectangle', className = '' }: SkeletonProps) {
  const style: CSSProperties = {
    width,
    height,
  }

  const shapeStyles = shape === 'circle' ? 'rounded-full' : 'rounded-md'

  return (
    <div
      aria-hidden="true"
      className={`animate-pulse bg-grey-200 ${shapeStyles} ${className}`}
      style={style}
    />
  )
}

export default Skeleton
