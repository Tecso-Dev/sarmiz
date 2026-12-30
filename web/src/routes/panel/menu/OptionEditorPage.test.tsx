import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMenuSeed, createMockMenuRepository } from '../../../features/menu/mockRepository'
import type { MenuRepository } from '../../../features/menu/repository'
import i18n from '../../../i18n/config'
import OptionEditorPage from './OptionEditorPage'

function renderPage(repository: MenuRepository, itemId = 'item-pasta') {
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  })

  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[`/panel/menu/items/${itemId}/options`]}>
        <Routes>
          <Route
            path="/panel/menu/items/:itemId/options"
            element={<OptionEditorPage repository={repository} />}
          />
          <Route path="/panel/menu" element={<p>Menu editor route</p>} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

describe('OptionEditorPage', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })

  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('fa')
  })

  it('shows groups with plain-language rules, Toman prices and a guest preview', async () => {
    const repository = createMockMenuRepository()
    renderPage(repository)

    expect(await screen.findByRole('heading', { name: 'Options editor' })).toBeInTheDocument()
    expect(await screen.findByText('Options for Alfredo pasta')).toBeInTheDocument()
    expect(screen.getByText('Group rule: Choose exactly one')).toBeInTheDocument()
    expect(screen.getByText('Group rule: Choose up to 3')).toBeInTheDocument()

    const preview = screen.getByRole('complementary', { name: 'Item sheet preview' })
    expect(within(preview).getByText('Alfredo pasta')).toBeInTheDocument()
    expect(within(preview).getByText('Size')).toBeInTheDocument()
    expect(within(preview).getByText('Regular')).toBeInTheDocument()
    expect(within(preview).getByText('+ 60,000 Toman')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Extras' }))

    expect(await within(preview).findByText('Extras')).toBeInTheDocument()
    expect(within(preview).getByText('Extra cheese')).toBeInTheDocument()
    expect(within(preview).getByText('+ 30,000 Toman')).toBeInTheDocument()
    expect(within(preview).getByText('Unavailable')).toBeInTheDocument()
  })

  it('rejects invalid min_select and max_select before submitting a group', async () => {
    const repository = createMockMenuRepository()
    const createGroupSpy = vi.spyOn(repository, 'createOptionGroup')
    renderPage(repository)

    fireEvent.click(await screen.findByRole('button', { name: 'Add group' }))
    const dialog = screen.getByRole('dialog', { name: 'Add group' })

    fireEvent.change(within(dialog).getByLabelText('Group name (Persian)'), {
      target: { value: 'اندازه' },
    })
    fireEvent.change(within(dialog).getByLabelText('Minimum selections'), {
      target: { value: '3' },
    })
    fireEvent.change(within(dialog).getByLabelText('Maximum selections'), {
      target: { value: '2' },
    })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Save' }))

    expect(
      await within(dialog).findByText(
        'Minimum selections cannot be greater than maximum selections.',
      ),
    ).toBeInTheDocument()
    expect(createGroupSpy).not.toHaveBeenCalled()

    fireEvent.change(within(dialog).getByLabelText('Minimum selections'), {
      target: { value: '0' },
    })
    fireEvent.change(within(dialog).getByLabelText('Maximum selections'), {
      target: { value: '0' },
    })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Save' }))

    expect(
      await within(dialog).findByText('Maximum selections must be at least 1.'),
    ).toBeInTheDocument()
    expect(createGroupSpy).not.toHaveBeenCalled()
  })

  it('saves a valid group and refreshes the menu query', async () => {
    const repository = createMockMenuRepository()
    const getMenuSpy = vi.spyOn(repository, 'getMenu')
    const createGroupSpy = vi.spyOn(repository, 'createOptionGroup')
    renderPage(repository)

    fireEvent.click(await screen.findByRole('button', { name: 'Add group' }))
    const dialog = screen.getByRole('dialog', { name: 'Add group' })

    fireEvent.change(within(dialog).getByLabelText('Group name (Persian)'), {
      target: { value: 'سس‌ها' },
    })
    fireEvent.change(within(dialog).getByLabelText('Group name (English)'), {
      target: { value: 'Sauces' },
    })
    fireEvent.change(within(dialog).getByLabelText('Minimum selections'), {
      target: { value: '۱' },
    })
    fireEvent.change(within(dialog).getByLabelText('Maximum selections'), {
      target: { value: '۳' },
    })
    expect(within(dialog).getByText('Group rule: Choose 1 to 3')).toBeInTheDocument()

    fireEvent.click(within(dialog).getByRole('button', { name: 'Save' }))

    await waitFor(() =>
      expect(createGroupSpy).toHaveBeenCalledWith('demo-venue', 'item-pasta', {
        name: { fa: 'سس‌ها', en: 'Sauces' },
        minSelect: 1,
        maxSelect: 3,
      }),
    )
    expect(await screen.findByText('Sauces')).toBeInTheDocument()
    await waitFor(() => expect(getMenuSpy.mock.calls.length).toBeGreaterThanOrEqual(2))
  })

  it('converts an option price difference from Toman to Rial before saving', async () => {
    const repository = createMockMenuRepository()
    const createOptionSpy = vi.spyOn(repository, 'createOption')
    renderPage(repository)

    fireEvent.click(await screen.findByRole('button', { name: 'Add option to Extras' }))
    const dialog = screen.getByRole('dialog', { name: 'Add option' })

    fireEvent.change(within(dialog).getByLabelText('Option name (Persian)'), {
      target: { value: 'سس پستو' },
    })
    fireEvent.change(within(dialog).getByLabelText('Price difference (Toman)'), {
      target: { value: '۳۵٬۰۰۰' },
    })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Save' }))

    await waitFor(() =>
      expect(createOptionSpy).toHaveBeenCalledWith('demo-venue', 'group-pasta-extras', {
        name: { fa: 'سس پستو' },
        priceDeltaRial: 350_000,
        isAvailable: true,
      }),
    )
    expect(await screen.findByText('سس پستو')).toBeInTheDocument()
  })

  it('rejects an invalid option price before submitting', async () => {
    const repository = createMockMenuRepository()
    const createOptionSpy = vi.spyOn(repository, 'createOption')
    renderPage(repository)

    fireEvent.click(await screen.findByRole('button', { name: 'Add option to Extras' }))
    const dialog = screen.getByRole('dialog', { name: 'Add option' })

    fireEvent.change(within(dialog).getByLabelText('Option name (Persian)'), {
      target: { value: 'سس پستو' },
    })
    fireEvent.change(within(dialog).getByLabelText('Price difference (Toman)'), {
      target: { value: 'پنجاه' },
    })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Save' }))

    expect(
      await within(dialog).findByText('Enter the price difference in Toman as a whole number.'),
    ).toBeInTheDocument()
    expect(createOptionSpy).not.toHaveBeenCalled()
  })

  it('reorders groups with the keyboard and saves the full order once', async () => {
    const repository = createMockMenuRepository()
    const reorderGroupsSpy = vi.spyOn(repository, 'reorderOptionGroups')
    renderPage(repository)

    await screen.findByText('Group rule: Choose up to 3')
    fireEvent.click(screen.getByRole('button', { name: 'Move group Extras up' }))

    await waitFor(() =>
      expect(reorderGroupsSpy).toHaveBeenCalledWith('demo-venue', 'item-pasta', [
        'group-pasta-extras',
        'group-pasta-size',
      ]),
    )
    expect(reorderGroupsSpy).toHaveBeenCalledTimes(1)
    expect(await screen.findByText('Order saved.')).toBeInTheDocument()
  })

  it('reorders options with the keyboard and saves the full order once', async () => {
    const repository = createMockMenuRepository()
    const reorderOptionsSpy = vi.spyOn(repository, 'reorderOptions')
    renderPage(repository)

    await screen.findByText('Group rule: Choose up to 3')
    fireEvent.click(screen.getByRole('button', { name: 'Move option Extra mushrooms up' }))

    await waitFor(() =>
      expect(reorderOptionsSpy).toHaveBeenCalledWith('demo-venue', 'group-pasta-extras', [
        'option-pasta-mushroom',
        'option-pasta-cheese',
      ]),
    )
    expect(reorderOptionsSpy).toHaveBeenCalledTimes(1)
    expect(await screen.findByText('Order saved.')).toBeInTheDocument()
  })

  it('reorders groups with drag and drop in one request', async () => {
    const repository = createMockMenuRepository()
    const reorderGroupsSpy = vi.spyOn(repository, 'reorderOptionGroups')
    renderPage(repository)

    const sizeTitle = await screen.findByRole('button', { name: 'Size' })
    const extrasTitle = screen.getByRole('button', { name: 'Extras' })
    const sizeItem = sizeTitle.closest('li') as HTMLLIElement
    const extrasItem = extrasTitle.closest('li') as HTMLLIElement

    expect(sizeItem).not.toBeNull()
    expect(extrasItem).not.toBeNull()

    const dataTransfer = {
      effectAllowed: '',
      setData: vi.fn(),
    }

    fireEvent.dragStart(extrasItem, { dataTransfer })
    fireEvent.dragOver(sizeItem, { dataTransfer })
    fireEvent.drop(sizeItem, { dataTransfer })

    await waitFor(() =>
      expect(reorderGroupsSpy).toHaveBeenCalledWith('demo-venue', 'item-pasta', [
        'group-pasta-extras',
        'group-pasta-size',
      ]),
    )
    expect(reorderGroupsSpy).toHaveBeenCalledTimes(1)
  })

  it('shows an empty state when an item has no option groups yet', async () => {
    const repository = createMockMenuRepository()
    renderPage(repository, 'item-tea')

    expect(await screen.findByText('No option groups yet')).toBeInTheDocument()
    expect(screen.getByRole('complementary', { name: 'Item sheet preview' })).toHaveTextContent(
      'No group to preview.',
    )
  })

  it('shows a not-found state for an unknown item and loads errors with retry', async () => {
    const repository = createMockMenuRepository()
    renderPage(repository, 'missing-item')

    expect(await screen.findByText('Item not found')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Back to menu editor' })).toHaveAttribute(
      'href',
      '/panel/menu',
    )
    cleanup()

    const seed = createMenuSeed()
    let attempts = 0
    const baseRepository = createMockMenuRepository(seed)
    const flakyRepository: MenuRepository = {
      ...baseRepository,
      getMenu: vi.fn(async () => {
        attempts += 1
        if (attempts === 1) {
          throw new Error('offline')
        }
        return seed
      }),
    }
    renderPage(flakyRepository)

    expect(await screen.findByText('Could not load the menu')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))

    expect(await screen.findByRole('button', { name: 'Add group' })).toBeInTheDocument()
    expect(attempts).toBe(2)
  })
})
