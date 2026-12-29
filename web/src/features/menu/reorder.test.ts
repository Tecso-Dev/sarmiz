import { describe, expect, it } from 'vitest'
import { moveId, moveIdTo } from './reorder'

describe('moveId', () => {
  const ids = ['a', 'b', 'c']

  it('moves an item up and down without mutating the input', () => {
    expect(moveId(ids, 'b', 'up')).toEqual(['b', 'a', 'c'])
    expect(moveId(ids, 'b', 'down')).toEqual(['a', 'c', 'b'])
    expect(ids).toEqual(['a', 'b', 'c'])
  })

  it('keeps the order at the edges or for an unknown id', () => {
    expect(moveId(ids, 'a', 'up')).toEqual(ids)
    expect(moveId(ids, 'c', 'down')).toEqual(ids)
    expect(moveId(ids, 'missing', 'up')).toEqual(ids)
  })
})

describe('moveIdTo', () => {
  it('places the dragged item at the target position', () => {
    expect(moveIdTo(['a', 'b', 'c'], 'a', 'c')).toEqual(['b', 'c', 'a'])
    expect(moveIdTo(['a', 'b', 'c'], 'c', 'a')).toEqual(['c', 'a', 'b'])
    expect(moveIdTo(['a', 'b', 'c'], 'c', 'b')).toEqual(['a', 'c', 'b'])
  })

  it('keeps the order when dropping on itself or an unknown id', () => {
    expect(moveIdTo(['a', 'b'], 'a', 'a')).toEqual(['a', 'b'])
    expect(moveIdTo(['a', 'b'], 'a', 'missing')).toEqual(['a', 'b'])
  })
})
