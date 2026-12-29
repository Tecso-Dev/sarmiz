import type { MenuRepository } from './repository'
import type { LocalizedText, MenuCategory, MenuEditorData, MenuItem, MenuItemDraft } from './types'

export const DEMO_VENUE_ID = 'demo-venue'

export function createMenuSeed(): MenuEditorData {
  return {
    venueId: DEMO_VENUE_ID,
    enabledLocales: ['fa', 'en'],
    categories: [
      {
        id: 'cat-drinks',
        name: { fa: 'نوشیدنی‌ها', en: 'Drinks' },
        sortOrder: 0,
        isActive: true,
      },
      {
        id: 'cat-mains',
        name: { fa: 'غذاهای اصلی', en: 'Main dishes' },
        sortOrder: 1,
        isActive: true,
      },
    ],
    items: [
      {
        id: 'item-coffee',
        categoryId: 'cat-drinks',
        name: { fa: 'قهوه', en: 'Coffee' },
        description: { fa: 'قهوه‌ی تازه‌دم‌شده', en: 'Freshly brewed coffee' },
        priceRial: 1_200_000,
        isAvailable: true,
        badges: ['popular'],
        dietTags: ['vegan'],
        allergens: [],
        sortOrder: 0,
        isActive: true,
      },
      {
        id: 'item-tea',
        categoryId: 'cat-drinks',
        name: { fa: 'چای', en: 'Tea' },
        description: { fa: 'چای سیاه', en: 'Black tea' },
        priceRial: 800_000,
        isAvailable: false,
        badges: [],
        dietTags: ['vegan', 'caffeine_free'],
        allergens: [],
        sortOrder: 1,
        isActive: true,
      },
      {
        id: 'item-pasta',
        categoryId: 'cat-mains',
        name: { fa: 'پاستا آلفردو', en: 'Alfredo pasta' },
        description: { fa: 'با سس خامه‌ای', en: 'With creamy sauce' },
        priceRial: 2_800_000,
        isAvailable: true,
        badges: ['chef'],
        dietTags: ['vegetarian'],
        allergens: ['gluten', 'dairy'],
        sortOrder: 0,
        isActive: true,
      },
    ],
  }
}

function readFileAsDataUrl(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result))
    reader.onerror = () => reject(reader.error ?? new Error('Could not read image'))
    reader.readAsDataURL(file)
  })
}

export function createMockMenuRepository(initialSeed?: MenuEditorData): MenuRepository {
  const state: MenuEditorData = structuredClone(initialSeed ?? createMenuSeed())
  let nextId = 1

  function createId(prefix: string): string {
    const id = `${prefix}-${nextId}`
    nextId += 1
    return id
  }

  function orderedIds<T extends { id: string }>(records: T[], ids: string[]): T[] {
    const byId = new Map(records.map((record) => [record.id, record]))
    const ordered: T[] = []

    for (const id of ids) {
      const record = byId.get(id)
      if (record) {
        ordered.push(record)
        byId.delete(id)
      }
    }

    for (const record of byId.values()) {
      ordered.push(record)
    }

    return ordered
  }

  return {
    async getMenu() {
      return structuredClone(state)
    },

    async createCategory(_venueId, name) {
      const category: MenuCategory = {
        id: createId('cat'),
        name: structuredClone(name),
        sortOrder: state.categories.length,
        isActive: true,
      }
      state.categories.push(category)
    },

    async updateCategory(_venueId, categoryId, name) {
      const category = state.categories.find((item) => item.id === categoryId)
      if (category) {
        category.name = structuredClone(name)
      }
    },

    async deleteCategory(_venueId, categoryId) {
      state.categories = state.categories.filter((category) => category.id !== categoryId)
      state.items = state.items.filter((item) => item.categoryId !== categoryId)
    },

    async reorderCategories(_venueId, ids) {
      state.categories = orderedIds(state.categories, ids).map((category, index) => ({
        ...category,
        sortOrder: index,
      }))
    },

    async createItem(_venueId, draft) {
      const categoryItems = state.items.filter((item) => item.categoryId === draft.categoryId)
      const item: MenuItem = {
        id: createId('item'),
        categoryId: draft.categoryId,
        name: structuredClone(draft.name),
        description: structuredClone(draft.description),
        priceRial: draft.priceRial,
        mediaUrl: draft.mediaUrl,
        isAvailable: draft.isAvailable,
        badges: [...draft.badges],
        dietTags: [...draft.dietTags],
        allergens: [...draft.allergens],
        sortOrder: categoryItems.length,
        isActive: true,
      }
      state.items.push(item)
    },

    async updateItem(_venueId, itemId, draft) {
      const item = state.items.find((current) => current.id === itemId)
      if (!item) {
        return
      }

      const previousCategoryId = item.categoryId
      const categoryItems = state.items.filter(
        (current) => current.categoryId === draft.categoryId && current.id !== itemId,
      )

      item.categoryId = draft.categoryId
      item.name = structuredClone(draft.name)
      item.description = structuredClone(draft.description)
      item.priceRial = draft.priceRial
      item.mediaUrl = draft.mediaUrl
      item.isAvailable = draft.isAvailable
      item.badges = [...draft.badges]
      item.dietTags = [...draft.dietTags]
      item.allergens = [...draft.allergens]

      if (previousCategoryId !== draft.categoryId) {
        item.sortOrder = categoryItems.length
      }
    },

    async deleteItem(_venueId, itemId) {
      state.items = state.items.filter((item) => item.id !== itemId)
    },

    async reorderItems(_venueId, categoryId, ids) {
      const categoryItems = state.items.filter((item) => item.categoryId === categoryId)
      const ordered = orderedIds(categoryItems, ids)
      const sortOrderById = new Map(ordered.map((item, index) => [item.id, index]))

      state.items = state.items.map((item) =>
        item.categoryId === categoryId && sortOrderById.has(item.id)
          ? { ...item, sortOrder: sortOrderById.get(item.id) ?? item.sortOrder }
          : item,
      )
    },

    async uploadImage(file, onProgress) {
      const url = await readFileAsDataUrl(file)
      onProgress(100)
      return { url }
    },
  }
}

export const mockMenuRepository = createMockMenuRepository()

export type { LocalizedText, MenuEditorData, MenuItemDraft }
