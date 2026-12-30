import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { qk } from '../../api/queryKeys'
import { mockMenuRepository } from './mockRepository'
import type { MenuRepository } from './repository'
import type { LocalizedText, MenuItemDraft, OptionDraft, OptionGroupDraft } from './types'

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

  const createOptionGroup = useMutation({
    mutationFn: ({ itemId, draft }: { itemId: string; draft: OptionGroupDraft }) =>
      repository.createOptionGroup(venueId, itemId, draft),
    onSuccess: invalidateMenu,
  })

  const updateOptionGroup = useMutation({
    mutationFn: ({ groupId, draft }: { groupId: string; draft: OptionGroupDraft }) =>
      repository.updateOptionGroup(venueId, groupId, draft),
    onSuccess: invalidateMenu,
  })

  const deleteOptionGroup = useMutation({
    mutationFn: (groupId: string) => repository.deleteOptionGroup(venueId, groupId),
    onSuccess: invalidateMenu,
  })

  const reorderOptionGroups = useMutation({
    mutationFn: ({ itemId, orderedIds }: { itemId: string; orderedIds: string[] }) =>
      repository.reorderOptionGroups(venueId, itemId, orderedIds),
    onSuccess: invalidateMenu,
  })

  const saveOption = useMutation({
    mutationFn: ({
      optionId,
      groupId,
      draft,
    }: {
      optionId?: string
      groupId: string
      draft: OptionDraft
    }) =>
      optionId
        ? repository.updateOption(venueId, optionId, draft)
        : repository.createOption(venueId, groupId, draft),
    onSuccess: invalidateMenu,
  })

  const deleteOption = useMutation({
    mutationFn: (optionId: string) => repository.deleteOption(venueId, optionId),
    onSuccess: invalidateMenu,
  })

  const reorderOptions = useMutation({
    mutationFn: ({ groupId, orderedIds }: { groupId: string; orderedIds: string[] }) =>
      repository.reorderOptions(venueId, groupId, orderedIds),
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
    createOptionGroup,
    updateOptionGroup,
    deleteOptionGroup,
    reorderOptionGroups,
    saveOption,
    deleteOption,
    reorderOptions,
  }
}
