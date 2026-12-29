import type { ContentLocale } from '../../i18n/locales'
import type { Allergen, DietTag, MenuBadge } from './taxonomy'

export type LocalizedText = Partial<Record<ContentLocale, string>>

export interface MenuCategory {
  id: string
  name: LocalizedText
  sortOrder: number
  isActive: boolean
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
  sortOrder: number
  isActive: boolean
}

export interface MenuEditorData {
  venueId: string
  enabledLocales: ContentLocale[]
  categories: MenuCategory[]
  items: MenuItem[]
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
