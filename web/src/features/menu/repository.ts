import type { LocalizedText, MenuEditorData, MenuItemDraft } from './types'

export interface MenuRepository {
  getMenu(venueId: string): Promise<MenuEditorData>
  createCategory(venueId: string, name: LocalizedText): Promise<void>
  updateCategory(venueId: string, categoryId: string, name: LocalizedText): Promise<void>
  deleteCategory(venueId: string, categoryId: string): Promise<void>
  reorderCategories(venueId: string, orderedIds: string[]): Promise<void>
  createItem(venueId: string, draft: MenuItemDraft): Promise<void>
  updateItem(venueId: string, itemId: string, draft: MenuItemDraft): Promise<void>
  deleteItem(venueId: string, itemId: string): Promise<void>
  reorderItems(venueId: string, categoryId: string, orderedIds: string[]): Promise<void>
  uploadImage(file: File, onProgress: (percent: number) => void): Promise<{ url: string }>
}
