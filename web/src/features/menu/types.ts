import type { ContentLocale } from '../../i18n/locales'
import type { Allergen, DietTag, MenuBadge } from './taxonomy'

export type LocalizedText = Partial<Record<ContentLocale, string>>

export interface MenuCategory {
  id: string
  name: LocalizedText
  sortOrder: number
  isActive: boolean
}

export interface MenuOption {
  id: string
  groupId: string
  name: LocalizedText
  priceDeltaRial: number
  isAvailable: boolean
  sortOrder: number
}

export interface OptionGroup {
  id: string
  itemId: string
  name: LocalizedText
  minSelect: number
  maxSelect: number
  sortOrder: number
  options: MenuOption[]
}

export interface MenuItem {
  id: string
  categoryId: string
  name: LocalizedText
  description: LocalizedText
  priceRial: number
  mediaId?: string
  mediaUrl?: string
  isAvailable: boolean
  badges: MenuBadge[]
  dietTags: DietTag[]
  allergens: Allergen[]
  optionGroups: OptionGroup[]
  sortOrder: number
  isActive: boolean
}

export interface MenuEditorData {
  venueId: string
  enabledLocales: ContentLocale[]
  categories: MenuCategory[]
  items: MenuItem[]
}

export interface OptionGroupDraft {
  name: LocalizedText
  minSelect: number
  maxSelect: number
}

export interface OptionDraft {
  name: LocalizedText
  priceDeltaRial: number
  isAvailable: boolean
}

export interface MenuItemDraft {
  categoryId: string
  name: LocalizedText
  description: LocalizedText
  priceRial: number
  mediaUrl?: string
  isAvailable: boolean
  badges: MenuBadge[]
  dietTags: DietTag[]
  allergens: Allergen[]
}
