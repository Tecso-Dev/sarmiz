import type { MenuRepository } from './repository'
import type {
  LocalizedText,
  MenuCategory,
  MenuEditorData,
  MenuItem,
  MenuItemDraft,
  MenuOption,
  OptionGroup,
} from './types'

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
        optionGroups: [
          {
            id: 'group-coffee-size',
            itemId: 'item-coffee',
            name: { fa: 'اندازه', en: 'Size' },
            minSelect: 1,
            maxSelect: 1,
            sortOrder: 0,
            options: [
              {
                id: 'option-coffee-small',
                groupId: 'group-coffee-size',
                name: { fa: 'کوچک', en: 'Small' },
                priceDeltaRial: 0,
                isAvailable: true,
                sortOrder: 0,
              },
              {
                id: 'option-coffee-large',
                groupId: 'group-coffee-size',
                name: { fa: 'بزرگ', en: 'Large' },
                priceDeltaRial: 200_000,
                isAvailable: true,
                sortOrder: 1,
              },
            ],
          },
        ],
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
        optionGroups: [],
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
        optionGroups: [
          {
            id: 'group-pasta-size',
            itemId: 'item-pasta',
            name: { fa: 'اندازه', en: 'Size' },
            minSelect: 1,
            maxSelect: 1,
            sortOrder: 0,
            options: [
              {
                id: 'option-pasta-regular',
                groupId: 'group-pasta-size',
                name: { fa: 'معمولی', en: 'Regular' },
                priceDeltaRial: 0,
                isAvailable: true,
                sortOrder: 0,
              },
              {
                id: 'option-pasta-large',
                groupId: 'group-pasta-size',
                name: { fa: 'بزرگ', en: 'Large' },
                priceDeltaRial: 600_000,
                isAvailable: true,
                sortOrder: 1,
              },
            ],
          },
          {
            id: 'group-pasta-extras',
            itemId: 'item-pasta',
            name: { fa: 'افزودنی‌ها', en: 'Extras' },
            minSelect: 0,
            maxSelect: 3,
            sortOrder: 1,
            options: [
              {
                id: 'option-pasta-cheese',
                groupId: 'group-pasta-extras',
                name: { fa: 'پنیر اضافه', en: 'Extra cheese' },
                priceDeltaRial: 300_000,
                isAvailable: true,
                sortOrder: 0,
              },
              {
                id: 'option-pasta-mushroom',
                groupId: 'group-pasta-extras',
                name: { fa: 'قارچ اضافه', en: 'Extra mushrooms' },
                priceDeltaRial: 200_000,
                isAvailable: false,
                sortOrder: 1,
              },
            ],
          },
        ],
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

  function findGroup(groupId: string): { item: MenuItem; group: OptionGroup } | null {
    for (const item of state.items) {
      const group = item.optionGroups.find((candidate) => candidate.id === groupId)
      if (group) {
        return { item, group }
      }
    }

    return null
  }

  function findOption(optionId: string): { group: OptionGroup; option: MenuOption } | null {
    for (const item of state.items) {
      for (const group of item.optionGroups) {
        const option = group.options.find((candidate) => candidate.id === optionId)
        if (option) {
          return { group, option }
        }
      }
    }

    return null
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
        optionGroups: [],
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

    async createOptionGroup(_venueId, itemId, draft) {
      const item = state.items.find((candidate) => candidate.id === itemId)
      if (!item) {
        return
      }

      item.optionGroups.push({
        id: createId('group'),
        itemId,
        name: structuredClone(draft.name),
        minSelect: draft.minSelect,
        maxSelect: draft.maxSelect,
        sortOrder: item.optionGroups.length,
        options: [],
      })
    },

    async updateOptionGroup(_venueId, groupId, draft) {
      const found = findGroup(groupId)
      if (!found) {
        return
      }

      found.group.name = structuredClone(draft.name)
      found.group.minSelect = draft.minSelect
      found.group.maxSelect = draft.maxSelect
    },

    async deleteOptionGroup(_venueId, groupId) {
      state.items = state.items.map((item) => {
        const remaining = item.optionGroups.filter((group) => group.id !== groupId)
        if (remaining.length === item.optionGroups.length) {
          return item
        }

        return {
          ...item,
          optionGroups: remaining.map((group, index) => ({ ...group, sortOrder: index })),
        }
      })
    },

    async reorderOptionGroups(_venueId, itemId, ids) {
      const item = state.items.find((candidate) => candidate.id === itemId)
      if (!item) {
        return
      }

      item.optionGroups = orderedIds(item.optionGroups, ids).map((group, index) => ({
        ...group,
        sortOrder: index,
      }))
    },

    async createOption(_venueId, groupId, draft) {
      const found = findGroup(groupId)
      if (!found) {
        return
      }

      found.group.options.push({
        id: createId('option'),
        groupId,
        name: structuredClone(draft.name),
        priceDeltaRial: draft.priceDeltaRial,
        isAvailable: draft.isAvailable,
        sortOrder: found.group.options.length,
      })
    },

    async updateOption(_venueId, optionId, draft) {
      const found = findOption(optionId)
      if (!found) {
        return
      }

      found.option.name = structuredClone(draft.name)
      found.option.priceDeltaRial = draft.priceDeltaRial
      found.option.isAvailable = draft.isAvailable
    },

    async deleteOption(_venueId, optionId) {
      for (const item of state.items) {
        for (const group of item.optionGroups) {
          const remaining = group.options.filter((option) => option.id !== optionId)
          if (remaining.length !== group.options.length) {
            group.options = remaining.map((option, index) => ({ ...option, sortOrder: index }))
          }
        }
      }
    },

    async reorderOptions(_venueId, groupId, ids) {
      const found = findGroup(groupId)
      if (!found) {
        return
      }

      found.group.options = orderedIds(found.group.options, ids).map((option, index) => ({
        ...option,
        sortOrder: index,
      }))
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
