import { useState, type DragEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import EmptyState from '../../../components/ui/EmptyState'
import Button from '../../../components/ui/Button'
import Skeleton from '../../../components/ui/Skeleton'
import { moveId, moveIdTo, type ReorderDirection } from '../../../features/menu/reorder'
import { DEMO_VENUE_ID, mockMenuRepository } from '../../../features/menu/mockRepository'
import type { MenuRepository } from '../../../features/menu/repository'
import type { MenuCategory, MenuItem } from '../../../features/menu/types'
import { useMenu, useMenuMutations } from '../../../features/menu/useMenu'
import { formatToman } from '../../../lib/money'
import { resolveLocalizedText } from '../../../i18n/locales'
import CategoryFormModal from './CategoryFormModal'
import ItemFormModal from './ItemFormModal'

type MenuEditorPageProps = {
  venueId?: string
  repository?: MenuRepository
}

type CategoryFormState = { category?: MenuCategory } | null
type ItemFormState = { item?: MenuItem } | null

function MenuEditorPage({
  venueId = DEMO_VENUE_ID,
  repository = mockMenuRepository,
}: MenuEditorPageProps) {
  const { t, i18n } = useTranslation()
  const menuQuery = useMenu(venueId, repository)
  const mutations = useMenuMutations(venueId, repository)
  const [selectedCategoryId, setSelectedCategoryId] = useState<string | null>(null)
  const [categoryForm, setCategoryForm] = useState<CategoryFormState>(null)
  const [itemForm, setItemForm] = useState<ItemFormState>(null)
  const [draggedCategoryId, setDraggedCategoryId] = useState<string | null>(null)
  const [draggedItemId, setDraggedItemId] = useState<string | null>(null)
  const [actionMessage, setActionMessage] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)

  const menu = menuQuery.data
  const categories = menu ? [...menu.categories].sort((a, b) => a.sortOrder - b.sortOrder) : []
  const activeCategory =
    categories.find((category) => category.id === selectedCategoryId) ?? categories[0]
  const activeItems =
    menu && activeCategory
      ? menu.items
          .filter((item) => item.categoryId === activeCategory.id)
          .sort((a, b) => a.sortOrder - b.sortOrder)
      : []

  function categoryName(category: MenuCategory): string {
    return resolveLocalizedText(category.name, i18n.language)
  }

  function itemName(item: MenuItem): string {
    return resolveLocalizedText(item.name, i18n.language)
  }

  function clearActionMessages() {
    setActionMessage(null)
    setActionError(null)
  }

  function reorderCategories(orderedIds: string[]) {
    clearActionMessages()
    mutations.reorderCategories.mutate(orderedIds, {
      onSuccess: () => setActionMessage(t('menuEditor.reorderSaved')),
      onError: () => setActionError(t('menuEditor.reorderFailed')),
    })
  }

  function reorderItems(categoryId: string, orderedIds: string[]) {
    clearActionMessages()
    mutations.reorderItems.mutate(
      { categoryId, orderedIds },
      {
        onSuccess: () => setActionMessage(t('menuEditor.reorderSaved')),
        onError: () => setActionError(t('menuEditor.reorderFailed')),
      },
    )
  }

  function moveCategory(id: string, direction: ReorderDirection) {
    const currentIds = categories.map((category) => category.id)
    const nextIds = moveId(currentIds, id, direction)

    if (nextIds.join('|') !== currentIds.join('|')) {
      reorderCategories(nextIds)
    }
  }

  function moveItem(id: string, direction: ReorderDirection) {
    if (!activeCategory) {
      return
    }

    const currentIds = activeItems.map((item) => item.id)
    const nextIds = moveId(currentIds, id, direction)

    if (nextIds.join('|') !== currentIds.join('|')) {
      reorderItems(activeCategory.id, nextIds)
    }
  }

  function handleCategoryDrop(targetId: string) {
    if (!draggedCategoryId || draggedCategoryId === targetId) {
      setDraggedCategoryId(null)
      return
    }

    const currentIds = categories.map((category) => category.id)
    const nextIds = moveIdTo(currentIds, draggedCategoryId, targetId)
    setDraggedCategoryId(null)

    if (nextIds.join('|') !== currentIds.join('|')) {
      reorderCategories(nextIds)
    }
  }

  function handleItemDrop(targetId: string) {
    if (!activeCategory || !draggedItemId || draggedItemId === targetId) {
      setDraggedItemId(null)
      return
    }

    const currentIds = activeItems.map((item) => item.id)
    const nextIds = moveIdTo(currentIds, draggedItemId, targetId)
    setDraggedItemId(null)

    if (nextIds.join('|') !== currentIds.join('|')) {
      reorderItems(activeCategory.id, nextIds)
    }
  }

  function startDrag(event: DragEvent<HTMLLIElement>, id: string) {
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = 'move'
      event.dataTransfer.setData('text/plain', id)
    }
  }

  function removeCategory(categoryId: string) {
    clearActionMessages()
    mutations.deleteCategory.mutate(categoryId, {
      onError: () => setActionError(t('menuEditor.saveFailed')),
    })
  }

  function removeItem(itemId: string) {
    clearActionMessages()
    mutations.deleteItem.mutate(itemId, {
      onError: () => setActionError(t('menuEditor.saveFailed')),
    })
  }

  return (
    <main className="mx-auto max-w-6xl p-4 text-text">
      <header className="mb-6 flex flex-col gap-2">
        <Link
          to="/panel"
          className="self-start font-sans text-sm text-espresso underline-offset-4 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso"
        >
          {t('panel.backToPanel')}
        </Link>
        <h1 className="font-sans text-2xl font-bold text-heading">{t('menuEditor.title')}</h1>
        <p className="font-sans text-sm text-grey-600">{t('menuEditor.description')}</p>
      </header>

      {actionMessage && (
        <p role="status" className="mb-4 font-sans text-sm text-success">
          {actionMessage}
        </p>
      )}

      {actionError && (
        <p role="alert" className="mb-4 font-sans text-sm text-error">
          {actionError}
        </p>
      )}

      {menuQuery.isPending && (
        <div role="status" className="flex flex-col gap-4">
          <p className="font-sans text-sm text-grey-600">{t('menuEditor.loading')}</p>
          <Skeleton height="3rem" />
          <Skeleton height="8rem" />
          <Skeleton height="8rem" />
        </div>
      )}

      {menuQuery.isError && (
        <EmptyState
          title={t('menuEditor.loadErrorTitle')}
          description={t('menuEditor.loadErrorDescription')}
          action={<Button onClick={() => menuQuery.refetch()}>{t('menuEditor.retry')}</Button>}
        />
      )}

      {menu && (
        <div className="grid gap-6 lg:grid-cols-[18rem_1fr]">
          <section aria-labelledby="categories-heading" className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h2 id="categories-heading" className="font-sans text-lg font-bold text-heading">
                {t('menuEditor.categories')}
              </h2>
              {categories.length > 0 && (
                <Button size="sm" onClick={() => setCategoryForm({})}>
                  {t('menuEditor.addCategory')}
                </Button>
              )}
            </div>

            {categories.length === 0 ? (
              <EmptyState
                title={t('menuEditor.emptyCategoriesTitle')}
                description={t('menuEditor.emptyCategoriesDescription')}
                action={
                  <Button onClick={() => setCategoryForm({})}>{t('menuEditor.addCategory')}</Button>
                }
              />
            ) : (
              <ul className="flex flex-col gap-2">
                {categories.map((category, index) => {
                  const name = categoryName(category)

                  return (
                    <li
                      key={category.id}
                      draggable
                      onDragStart={(event) => {
                        setDraggedCategoryId(category.id)
                        startDrag(event, category.id)
                      }}
                      onDragOver={(event) => event.preventDefault()}
                      onDrop={(event) => {
                        event.preventDefault()
                        handleCategoryDrop(category.id)
                      }}
                      onDragEnd={() => setDraggedCategoryId(null)}
                      className={`flex cursor-grab flex-wrap items-center gap-2 rounded-lg border bg-surface p-2 ${
                        activeCategory?.id === category.id ? 'border-espresso' : 'border-border'
                      }`}
                    >
                      <span
                        aria-hidden="true"
                        title={t('menuEditor.dragHandleNamed', { name })}
                        className="flex min-h-11 items-center text-grey-500"
                      >
                        ⋮⋮
                      </span>

                      <button
                        type="button"
                        aria-pressed={activeCategory?.id === category.id}
                        onClick={() => setSelectedCategoryId(category.id)}
                        className="min-h-11 flex-1 rounded-lg px-2 py-1 text-start font-sans text-sm font-bold text-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso"
                      >
                        <span dir="auto">{name}</span>
                      </button>

                      <div className="flex flex-wrap items-center gap-1">
                        <Button
                          size="sm"
                          variant="secondary"
                          aria-label={t('menuEditor.moveUpNamed', { name })}
                          disabled={index === 0}
                          onClick={() => moveCategory(category.id, 'up')}
                        >
                          <span aria-hidden="true">↑</span>
                        </Button>
                        <Button
                          size="sm"
                          variant="secondary"
                          aria-label={t('menuEditor.moveDownNamed', { name })}
                          disabled={index === categories.length - 1}
                          onClick={() => moveCategory(category.id, 'down')}
                        >
                          <span aria-hidden="true">↓</span>
                        </Button>
                        <Button
                          size="sm"
                          variant="secondary"
                          aria-label={t('menuEditor.editCategoryNamed', { name })}
                          onClick={() => setCategoryForm({ category })}
                        >
                          {t('menuEditor.edit')}
                        </Button>
                        <Button
                          size="sm"
                          variant="secondary"
                          aria-label={t('menuEditor.deleteCategoryNamed', { name })}
                          onClick={() => removeCategory(category.id)}
                        >
                          {t('menuEditor.delete')}
                        </Button>
                      </div>
                    </li>
                  )
                })}
              </ul>
            )}
          </section>

          <section aria-labelledby="items-heading" className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex flex-col gap-1">
                <h2 id="items-heading" className="font-sans text-lg font-bold text-heading">
                  {t('menuEditor.items')}
                </h2>
                {activeCategory && (
                  <p dir="auto" className="font-sans text-sm text-grey-600">
                    {categoryName(activeCategory)}
                  </p>
                )}
              </div>

              {activeCategory && (
                <Button onClick={() => setItemForm({})}>{t('menuEditor.addItem')}</Button>
              )}
            </div>

            {activeCategory && activeItems.length === 0 && (
              <EmptyState
                title={t('menuEditor.emptyItemsTitle')}
                description={t('menuEditor.emptyItemsDescription')}
                action={<Button onClick={() => setItemForm({})}>{t('menuEditor.addItem')}</Button>}
              />
            )}

            {activeCategory && activeItems.length > 0 && (
              <ul className="flex flex-col gap-2">
                {activeItems.map((item, index) => {
                  const name = itemName(item)

                  return (
                    <li
                      key={item.id}
                      draggable
                      onDragStart={(event) => {
                        setDraggedItemId(item.id)
                        startDrag(event, item.id)
                      }}
                      onDragOver={(event) => event.preventDefault()}
                      onDrop={(event) => {
                        event.preventDefault()
                        handleItemDrop(item.id)
                      }}
                      onDragEnd={() => setDraggedItemId(null)}
                      className="flex cursor-grab flex-wrap items-center gap-3 rounded-lg border border-border bg-surface p-3"
                    >
                      <span
                        aria-hidden="true"
                        title={t('menuEditor.dragHandleNamed', { name })}
                        className="flex min-h-11 items-center text-grey-500"
                      >
                        ⋮⋮
                      </span>

                      {item.mediaUrl ? (
                        <img
                          src={item.mediaUrl}
                          alt={name}
                          className="h-16 w-16 shrink-0 rounded-lg border border-border object-cover"
                        />
                      ) : (
                        <div
                          aria-hidden="true"
                          className="h-16 w-16 shrink-0 rounded-lg border border-border bg-grey-100"
                        />
                      )}

                      <div className="flex min-w-40 flex-1 flex-col gap-1">
                        <h3 dir="auto" className="font-sans font-bold text-heading">
                          {name}
                        </h3>
                        <p className="font-sans text-sm text-text">
                          {formatToman(item.priceRial, i18n.language, t('common.toman'))}
                        </p>
                        <div className="flex flex-wrap items-center gap-2">
                          <span
                            className={`rounded-full px-2 py-0.5 font-sans text-xs font-bold ${
                              item.isAvailable
                                ? 'bg-success/10 text-success'
                                : 'bg-grey-100 text-grey-700'
                            }`}
                          >
                            {item.isAvailable
                              ? t('menuEditor.available')
                              : t('menuEditor.unavailable')}
                          </span>
                          {item.badges.map((badge) => (
                            <span
                              key={badge}
                              className="rounded-full bg-cream px-2 py-0.5 font-sans text-xs text-espresso"
                            >
                              {t(`menuTaxonomy.badges.${badge}`)}
                            </span>
                          ))}
                        </div>
                      </div>

                      <div className="flex flex-wrap items-center gap-1">
                        <Button
                          size="sm"
                          variant="secondary"
                          aria-label={t('menuEditor.moveUpNamed', { name })}
                          disabled={index === 0}
                          onClick={() => moveItem(item.id, 'up')}
                        >
                          <span aria-hidden="true">↑</span>
                        </Button>
                        <Button
                          size="sm"
                          variant="secondary"
                          aria-label={t('menuEditor.moveDownNamed', { name })}
                          disabled={index === activeItems.length - 1}
                          onClick={() => moveItem(item.id, 'down')}
                        >
                          <span aria-hidden="true">↓</span>
                        </Button>
                        <Button
                          size="sm"
                          variant="secondary"
                          aria-label={t('menuEditor.editItemNamed', { name })}
                          onClick={() => setItemForm({ item })}
                        >
                          {t('menuEditor.edit')}
                        </Button>
                        <Link
                          to={`/panel/menu/items/${item.id}/options`}
                          aria-label={t('optionEditor.optionsForItem', { name })}
                          className="inline-flex min-h-11 items-center justify-center rounded-lg border border-espresso bg-surface px-3 py-2 font-sans text-sm font-bold text-espresso transition-colors hover:bg-grey-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso"
                        >
                          {t('optionEditor.options')}
                        </Link>
                        <Button
                          size="sm"
                          variant="secondary"
                          aria-label={t('menuEditor.deleteItemNamed', { name })}
                          onClick={() => removeItem(item.id)}
                        >
                          {t('menuEditor.delete')}
                        </Button>
                      </div>
                    </li>
                  )
                })}
              </ul>
            )}
          </section>
        </div>
      )}

      {categoryForm && menu && (
        <CategoryFormModal
          key={categoryForm.category?.id ?? 'new-category'}
          initial={categoryForm.category}
          enabledLocales={menu.enabledLocales}
          onClose={() => setCategoryForm(null)}
          onSubmit={async (name) => {
            if (categoryForm.category) {
              await mutations.updateCategory.mutateAsync({
                categoryId: categoryForm.category.id,
                name,
              })
            } else {
              await mutations.createCategory.mutateAsync(name)
            }
          }}
        />
      )}

      {itemForm && menu && (
        <ItemFormModal
          key={itemForm.item?.id ?? 'new-item'}
          initial={itemForm.item}
          categories={categories}
          enabledLocales={menu.enabledLocales}
          defaultCategoryId={activeCategory?.id}
          uploadImage={(file, onProgress) => repository.uploadImage(file, onProgress)}
          onClose={() => setItemForm(null)}
          onSubmit={async (draft) => {
            await mutations.saveItem.mutateAsync({
              itemId: itemForm.item?.id,
              draft,
            })
          }}
        />
      )}
    </main>
  )
}

export default MenuEditorPage
