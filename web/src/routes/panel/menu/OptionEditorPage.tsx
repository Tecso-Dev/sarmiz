import { useState, type DragEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import Button from '../../../components/ui/Button'
import EmptyState from '../../../components/ui/EmptyState'
import Skeleton from '../../../components/ui/Skeleton'
import OptionPriceLabel from '../../../features/menu/OptionPriceLabel'
import { DEMO_VENUE_ID, mockMenuRepository } from '../../../features/menu/mockRepository'
import { describeSelectionRule } from '../../../features/menu/optionsRules'
import { moveId, moveIdTo, type ReorderDirection } from '../../../features/menu/reorder'
import type { MenuRepository } from '../../../features/menu/repository'
import type { MenuOption, OptionGroup } from '../../../features/menu/types'
import { useMenu, useMenuMutations } from '../../../features/menu/useMenu'
import { useRuleText } from '../../../features/menu/useRuleText'
import { resolveLocalizedText } from '../../../i18n/locales'
import OptionFormModal from './OptionFormModal'
import OptionGroupFormModal from './OptionGroupFormModal'
import OptionGroupPreview from './OptionGroupPreview'

type OptionEditorPageProps = {
  venueId?: string
  repository?: MenuRepository
}

type GroupFormState = { group?: OptionGroup } | null
type OptionFormState = { groupId: string; option?: MenuOption } | null
type DraggedOption = { groupId: string; optionId: string } | null

function OptionEditorPage({
  venueId = DEMO_VENUE_ID,
  repository = mockMenuRepository,
}: OptionEditorPageProps) {
  const { t, i18n } = useTranslation()
  const { itemId } = useParams<{ itemId: string }>()
  const menuQuery = useMenu(venueId, repository)
  const mutations = useMenuMutations(venueId, repository)
  const ruleText = useRuleText()
  const [selectedGroupId, setSelectedGroupId] = useState<string | null>(null)
  const [groupForm, setGroupForm] = useState<GroupFormState>(null)
  const [optionForm, setOptionForm] = useState<OptionFormState>(null)
  const [draggedGroupId, setDraggedGroupId] = useState<string | null>(null)
  const [draggedOption, setDraggedOption] = useState<DraggedOption>(null)
  const [actionMessage, setActionMessage] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)

  const menu = menuQuery.data
  const item = menu?.items.find((candidate) => candidate.id === itemId)
  const groups = item ? [...item.optionGroups].sort((a, b) => a.sortOrder - b.sortOrder) : []
  const activeGroup = groups.find((group) => group.id === selectedGroupId) ?? groups[0] ?? undefined

  function groupName(group: OptionGroup): string {
    return resolveLocalizedText(group.name, i18n.language)
  }

  function optionName(option: MenuOption): string {
    return resolveLocalizedText(option.name, i18n.language)
  }

  function sortedOptions(group: OptionGroup): MenuOption[] {
    return [...group.options].sort((a, b) => a.sortOrder - b.sortOrder)
  }

  function clearActionMessages() {
    setActionMessage(null)
    setActionError(null)
  }

  function reorderGroups(nextIds: string[]) {
    if (!item) {
      return
    }

    clearActionMessages()
    mutations.reorderOptionGroups.mutate(
      { itemId: item.id, orderedIds: nextIds },
      {
        onSuccess: () => setActionMessage(t('menuEditor.reorderSaved')),
        onError: () => setActionError(t('menuEditor.reorderFailed')),
      },
    )
  }

  function moveGroup(id: string, direction: ReorderDirection) {
    const currentIds = groups.map((group) => group.id)
    const nextIds = moveId(currentIds, id, direction)

    if (nextIds.join('|') !== currentIds.join('|')) {
      reorderGroups(nextIds)
    }
  }

  function handleGroupDrop(targetId: string) {
    if (!draggedGroupId || draggedGroupId === targetId) {
      setDraggedGroupId(null)
      return
    }

    const currentIds = groups.map((group) => group.id)
    const nextIds = moveIdTo(currentIds, draggedGroupId, targetId)
    setDraggedGroupId(null)

    if (nextIds.join('|') !== currentIds.join('|')) {
      reorderGroups(nextIds)
    }
  }

  function reorderOptions(groupId: string, nextIds: string[]) {
    clearActionMessages()
    mutations.reorderOptions.mutate(
      { groupId, orderedIds: nextIds },
      {
        onSuccess: () => setActionMessage(t('menuEditor.reorderSaved')),
        onError: () => setActionError(t('menuEditor.reorderFailed')),
      },
    )
  }

  function moveOption(group: OptionGroup, id: string, direction: ReorderDirection) {
    const currentIds = sortedOptions(group).map((option) => option.id)
    const nextIds = moveId(currentIds, id, direction)

    if (nextIds.join('|') !== currentIds.join('|')) {
      reorderOptions(group.id, nextIds)
    }
  }

  function handleOptionDrop(group: OptionGroup, targetId: string) {
    if (
      !draggedOption ||
      draggedOption.groupId !== group.id ||
      draggedOption.optionId === targetId
    ) {
      setDraggedOption(null)
      return
    }

    const currentIds = sortedOptions(group).map((option) => option.id)
    const nextIds = moveIdTo(currentIds, draggedOption.optionId, targetId)
    setDraggedOption(null)

    if (nextIds.join('|') !== currentIds.join('|')) {
      reorderOptions(group.id, nextIds)
    }
  }

  function startDrag(event: DragEvent<HTMLLIElement>, id: string) {
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = 'move'
      event.dataTransfer.setData('text/plain', id)
    }
  }

  function removeGroup(groupId: string) {
    clearActionMessages()
    mutations.deleteOptionGroup.mutate(groupId, {
      onError: () => setActionError(t('menuEditor.saveFailed')),
    })
  }

  function removeOption(optionId: string) {
    clearActionMessages()
    mutations.deleteOption.mutate(optionId, {
      onError: () => setActionError(t('menuEditor.saveFailed')),
    })
  }

  return (
    <main className="mx-auto max-w-6xl p-4 text-text">
      <header className="mb-6 flex flex-col gap-2">
        <Link
          to="/panel/menu"
          className="self-start font-sans text-sm text-espresso underline-offset-4 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso"
        >
          {t('optionEditor.backToMenu')}
        </Link>
        <h1 className="font-sans text-2xl font-bold text-heading">{t('optionEditor.title')}</h1>
        {item && (
          <p dir="auto" className="font-sans text-lg font-bold text-text">
            {t('optionEditor.optionsForItem', {
              name: resolveLocalizedText(item.name, i18n.language),
            })}
          </p>
        )}
        <p className="font-sans text-sm text-grey-600">{t('optionEditor.description')}</p>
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

      {menu && !item && (
        <EmptyState
          title={t('optionEditor.itemNotFoundTitle')}
          description={t('optionEditor.itemNotFoundDescription')}
        />
      )}

      {menu && item && (
        <div className="grid gap-6 lg:grid-cols-[1fr_20rem]">
          <section aria-labelledby="option-groups-heading" className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h2 id="option-groups-heading" className="font-sans text-lg font-bold text-heading">
                {t('optionEditor.groups')}
              </h2>
              {groups.length > 0 && (
                <Button onClick={() => setGroupForm({})}>{t('optionEditor.addGroup')}</Button>
              )}
            </div>

            {groups.length === 0 ? (
              <EmptyState
                title={t('optionEditor.emptyGroupsTitle')}
                description={t('optionEditor.emptyGroupsDescription')}
                action={
                  <Button onClick={() => setGroupForm({})}>{t('optionEditor.addGroup')}</Button>
                }
              />
            ) : (
              <ul className="flex flex-col gap-3">
                {groups.map((group, groupIndex) => {
                  const name = groupName(group)
                  const rule = describeSelectionRule(
                    group.minSelect,
                    group.maxSelect,
                    i18n.language,
                  )
                  const options = sortedOptions(group)

                  return (
                    <li
                      key={group.id}
                      draggable
                      onDragStart={(event) => {
                        setDraggedGroupId(group.id)
                        startDrag(event, group.id)
                      }}
                      onDragOver={(event) => event.preventDefault()}
                      onDrop={(event) => {
                        event.preventDefault()
                        handleGroupDrop(group.id)
                      }}
                      onDragEnd={() => setDraggedGroupId(null)}
                      className={`flex cursor-grab flex-col gap-3 rounded-xl border bg-surface p-3 ${
                        activeGroup?.id === group.id ? 'border-espresso' : 'border-border'
                      }`}
                    >
                      <div className="flex flex-wrap items-center gap-2">
                        <span
                          aria-hidden="true"
                          title={t('menuEditor.dragHandleNamed', { name })}
                          className="flex min-h-11 items-center text-grey-500"
                        >
                          ⋮⋮
                        </span>

                        <button
                          type="button"
                          aria-pressed={activeGroup?.id === group.id}
                          onClick={() => setSelectedGroupId(group.id)}
                          className="min-h-11 flex-1 rounded-lg px-2 py-1 text-start font-sans text-sm font-bold text-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-espresso"
                        >
                          <span dir="auto">{name}</span>
                        </button>

                        <div className="flex flex-wrap items-center gap-1">
                          <Button
                            size="sm"
                            variant="secondary"
                            aria-label={t('optionEditor.moveGroupUpNamed', { name })}
                            disabled={groupIndex === 0}
                            onClick={() => moveGroup(group.id, 'up')}
                          >
                            <span aria-hidden="true">↑</span>
                          </Button>
                          <Button
                            size="sm"
                            variant="secondary"
                            aria-label={t('optionEditor.moveGroupDownNamed', { name })}
                            disabled={groupIndex === groups.length - 1}
                            onClick={() => moveGroup(group.id, 'down')}
                          >
                            <span aria-hidden="true">↓</span>
                          </Button>
                          <Button
                            size="sm"
                            variant="secondary"
                            aria-label={t('optionEditor.editGroupNamed', { name })}
                            onClick={() => {
                              setSelectedGroupId(group.id)
                              setGroupForm({ group })
                            }}
                          >
                            {t('menuEditor.edit')}
                          </Button>
                          <Button
                            size="sm"
                            variant="secondary"
                            aria-label={t('optionEditor.deleteGroupNamed', { name })}
                            onClick={() => removeGroup(group.id)}
                          >
                            {t('menuEditor.delete')}
                          </Button>
                        </div>
                      </div>

                      <p className="font-sans text-sm text-grey-600">
                        {t('optionEditor.ruleSummary', { rule: ruleText(rule) })}
                      </p>

                      <div className="flex flex-col gap-2 border-t border-border pt-3">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <h3 className="font-sans text-sm font-bold text-heading">
                            {t('optionEditor.options')}
                          </h3>
                          <Button
                            size="sm"
                            variant="secondary"
                            aria-label={t('optionEditor.addOptionToGroup', { name })}
                            onClick={() => setOptionForm({ groupId: group.id })}
                          >
                            {t('optionEditor.addOption')}
                          </Button>
                        </div>

                        {options.length === 0 ? (
                          <p className="font-sans text-xs text-grey-600">
                            {t('optionEditor.emptyOptions')}
                          </p>
                        ) : (
                          <ul
                            aria-label={t('optionEditor.optionsForItem', { name })}
                            className="flex flex-col gap-2"
                          >
                            {options.map((option, optionIndex) => {
                              const currentOptionName = optionName(option)

                              return (
                                <li
                                  key={option.id}
                                  draggable
                                  onDragStart={(event) => {
                                    event.stopPropagation()
                                    setDraggedOption({
                                      groupId: group.id,
                                      optionId: option.id,
                                    })
                                    startDrag(event, option.id)
                                  }}
                                  onDragOver={(event) => {
                                    event.preventDefault()
                                    event.stopPropagation()
                                  }}
                                  onDrop={(event) => {
                                    event.preventDefault()
                                    event.stopPropagation()
                                    handleOptionDrop(group, option.id)
                                  }}
                                  onDragEnd={(event) => {
                                    event.stopPropagation()
                                    setDraggedOption(null)
                                  }}
                                  className="flex cursor-grab flex-wrap items-center gap-2 rounded-lg border border-border bg-surface p-2"
                                >
                                  <span
                                    aria-hidden="true"
                                    title={t('menuEditor.dragHandleNamed', {
                                      name: currentOptionName,
                                    })}
                                    className="flex min-h-11 items-center text-grey-500"
                                  >
                                    ⋮⋮
                                  </span>

                                  <div className="flex min-w-32 flex-1 flex-col gap-0.5">
                                    <span
                                      dir="auto"
                                      className="font-sans text-sm font-bold text-text"
                                    >
                                      {currentOptionName}
                                    </span>
                                    <span className="flex flex-wrap items-center gap-2 font-sans text-xs text-grey-600">
                                      <OptionPriceLabel priceDeltaRial={option.priceDeltaRial} />
                                      {!option.isAvailable && (
                                        <span className="rounded-full bg-grey-200 px-2 py-0.5 font-bold text-grey-700">
                                          {t('menuEditor.unavailable')}
                                        </span>
                                      )}
                                    </span>
                                  </div>

                                  <div className="flex flex-wrap items-center gap-1">
                                    <Button
                                      size="sm"
                                      variant="secondary"
                                      aria-label={t('optionEditor.moveOptionUpNamed', {
                                        name: currentOptionName,
                                      })}
                                      disabled={optionIndex === 0}
                                      onClick={() => moveOption(group, option.id, 'up')}
                                    >
                                      <span aria-hidden="true">↑</span>
                                    </Button>
                                    <Button
                                      size="sm"
                                      variant="secondary"
                                      aria-label={t('optionEditor.moveOptionDownNamed', {
                                        name: currentOptionName,
                                      })}
                                      disabled={optionIndex === options.length - 1}
                                      onClick={() => moveOption(group, option.id, 'down')}
                                    >
                                      <span aria-hidden="true">↓</span>
                                    </Button>
                                    <Button
                                      size="sm"
                                      variant="secondary"
                                      aria-label={t('optionEditor.editOptionNamed', {
                                        name: currentOptionName,
                                      })}
                                      onClick={() => setOptionForm({ groupId: group.id, option })}
                                    >
                                      {t('menuEditor.edit')}
                                    </Button>
                                    <Button
                                      size="sm"
                                      variant="secondary"
                                      aria-label={t('optionEditor.deleteOptionNamed', {
                                        name: currentOptionName,
                                      })}
                                      onClick={() => removeOption(option.id)}
                                    >
                                      {t('menuEditor.delete')}
                                    </Button>
                                  </div>
                                </li>
                              )
                            })}
                          </ul>
                        )}
                      </div>
                    </li>
                  )
                })}
              </ul>
            )}
          </section>

          <OptionGroupPreview item={item} group={activeGroup} />
        </div>
      )}

      {groupForm && item && menu && (
        <OptionGroupFormModal
          key={groupForm.group?.id ?? 'new-group'}
          initial={groupForm.group}
          enabledLocales={menu.enabledLocales}
          onClose={() => setGroupForm(null)}
          onSubmit={async (draft) => {
            if (groupForm.group) {
              await mutations.updateOptionGroup.mutateAsync({
                groupId: groupForm.group.id,
                draft,
              })
            } else {
              await mutations.createOptionGroup.mutateAsync({
                itemId: item.id,
                draft,
              })
            }
          }}
        />
      )}

      {optionForm && menu && (
        <OptionFormModal
          key={optionForm.option?.id ?? `new-option-${optionForm.groupId}`}
          initial={optionForm.option}
          enabledLocales={menu.enabledLocales}
          onClose={() => setOptionForm(null)}
          onSubmit={async (draft) => {
            await mutations.saveOption.mutateAsync({
              optionId: optionForm.option?.id,
              groupId: optionForm.groupId,
              draft,
            })
          }}
        />
      )}
    </main>
  )
}

export default OptionEditorPage
