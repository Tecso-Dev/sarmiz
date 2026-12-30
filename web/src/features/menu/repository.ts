import type {
  LocalizedText,
  MenuEditorData,
  MenuItemDraft,
  OptionDraft,
  OptionGroupDraft,
} from './types'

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
  createOptionGroup(venueId: string, itemId: string, draft: OptionGroupDraft): Promise<void>
  updateOptionGroup(venueId: string, groupId: string, draft: OptionGroupDraft): Promise<void>
  deleteOptionGroup(venueId: string, groupId: string): Promise<void>
  reorderOptionGroups(venueId: string, itemId: string, orderedIds: string[]): Promise<void>
  createOption(venueId: string, groupId: string, draft: OptionDraft): Promise<void>
  updateOption(venueId: string, optionId: string, draft: OptionDraft): Promise<void>
  deleteOption(venueId: string, optionId: string): Promise<void>
  reorderOptions(venueId: string, groupId: string, orderedIds: string[]): Promise<void>
  uploadImage(file: File, onProgress: (percent: number) => void): Promise<{ url: string }>
}
