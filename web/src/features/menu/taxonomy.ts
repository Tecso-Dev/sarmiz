export const MENU_BADGES = ['popular', 'new', 'chef'] as const
export const DIET_TAGS = [
  'vegetarian',
  'vegan',
  'gluten_free',
  'sugar_free',
  'spicy',
  'caffeine_free',
] as const
export const ALLERGENS = [
  'gluten',
  'dairy',
  'egg',
  'nuts',
  'peanut',
  'soy',
  'sesame',
  'fish',
  'shellfish',
] as const

export type MenuBadge = (typeof MENU_BADGES)[number]
export type DietTag = (typeof DIET_TAGS)[number]
export type Allergen = (typeof ALLERGENS)[number]

export function isMenuBadge(value: string): value is MenuBadge {
  return (MENU_BADGES as readonly string[]).includes(value)
}

export function isDietTag(value: string): value is DietTag {
  return (DIET_TAGS as readonly string[]).includes(value)
}

export function isAllergen(value: string): value is Allergen {
  return (ALLERGENS as readonly string[]).includes(value)
}
