import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { qk } from '../../api/queryKeys'
import { mockMenuRepository } from './mockRepository'
import type { MenuRepository } from './repository'
import type { LocalizedText, MenuItemDraft } from './types'

export function useMenu(venueId: string, repository: MenuRepository = mockMenuRepository) {
  return useQuery({
    queryKey: qk.menu(venueId),
    queryFn: () => repository.getMenu(venueId),
    staleTime: 0,
  })
}

export function useMenuMutations(venueId: string, repository: MenuRepository = mockMenuRepository) {
  const queryClient = useQueryClient()
  const invalidateMenu = () => queryClient.invalidateQueries({ queryKey: qk.menu(venueId) })

  const createCategory = useMutation({
    mutationFn: (name: LocalizedText) => repository.createCategory(venueId, name),
    onSuccess: invalidateMenu,
  })

  const updateCategory = useMutation({
    mutationFn: ({ categoryId, name }: { categoryId: string; name: LocalizedText }) =>
      repository.updateCategory(venueId, categoryId, name),
    onSuccess: invalidateMenu,
  })

  const deleteCategory = useMutation({
    mutationFn: (categoryId: string) => repository.deleteCategory(venueId, categoryId),
    onSuccess: invalidateMenu,
  })

  const reorderCategories = useMutation({
    mutationFn: (orderedIds: string[]) => repository.reorderCategories(venueId, orderedIds),
    onSuccess: invalidateMenu,
  })

  const saveItem = useMutation({
    mutationFn: ({ itemId, draft }: { itemId?: string; draft: MenuItemDraft }) =>
      itemId
        ? repository.updateItem(venueId, itemId, draft)
        : repository.createItem(venueId, draft),
    onSuccess: invalidateMenu,
  })

  const deleteItem = useMutation({
    mutationFn: (itemId: string) => repository.deleteItem(venueId, itemId),
    onSuccess: invalidateMenu,
  })

  const reorderItems = useMutation({
    mutationFn: ({ categoryId, orderedIds }: { categoryId: string; orderedIds: string[] }) =>
      repository.reorderItems(venueId, categoryId, orderedIds),
    onSuccess: invalidateMenu,
  })

  return {
    createCategory,
    updateCategory,
    deleteCategory,
    reorderCategories,
    saveItem,
    deleteItem,
    reorderItems,
  }
}
