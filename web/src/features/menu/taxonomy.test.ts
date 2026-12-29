import { describe, expect, it } from 'vitest'
import { ALLERGENS, DIET_TAGS, MENU_BADGES, isAllergen, isDietTag, isMenuBadge } from './taxonomy'

describe('menu taxonomy', () => {
  it('matches the allowed values in SPEC section 7.2', () => {
    expect(MENU_BADGES).toEqual(['popular', 'new', 'chef'])
    expect(DIET_TAGS).toEqual([
      'vegetarian',
      'vegan',
      'gluten_free',
      'sugar_free',
      'spicy',
      'caffeine_free',
    ])
    expect(ALLERGENS).toEqual([
      'gluten',
      'dairy',
      'egg',
      'nuts',
      'peanut',
      'soy',
      'sesame',
      'fish',
      'shellfish',
    ])
  })

  it('rejects values outside the allowed lists', () => {
    expect(isMenuBadge('popular')).toBe(true)
    expect(isMenuBadge('discounted')).toBe(false)
    expect(isDietTag('keto')).toBe(false)
    expect(isAllergen('mustard')).toBe(false)
  })
})
