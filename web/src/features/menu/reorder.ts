export type ReorderDirection = 'up' | 'down'

export function moveId(ids: readonly string[], id: string, direction: ReorderDirection): string[] {
  const index = ids.indexOf(id)

  if (index === -1) {
    return [...ids]
  }

  const targetIndex = direction === 'up' ? index - 1 : index + 1

  if (targetIndex < 0 || targetIndex >= ids.length) {
    return [...ids]
  }

  const next = [...ids]
  ;[next[index], next[targetIndex]] = [next[targetIndex], next[index]]

  return next
}

export function moveIdTo(ids: readonly string[], id: string, targetId: string): string[] {
  if (id === targetId) {
    return [...ids]
  }

  const fromIndex = ids.indexOf(id)
  const targetIndex = ids.indexOf(targetId)

  if (fromIndex === -1 || targetIndex === -1) {
    return [...ids]
  }

  const next = ids.filter((currentId) => currentId !== id)
  next.splice(targetIndex, 0, id)

  return next
}
