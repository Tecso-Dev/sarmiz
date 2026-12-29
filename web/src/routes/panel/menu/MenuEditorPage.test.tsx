import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMenuSeed, createMockMenuRepository } from '../../../features/menu/mockRepository'
import type { MenuRepository } from '../../../features/menu/repository'
import i18n from '../../../i18n/config'
import MenuEditorPage from './MenuEditorPage'

function renderPage(repository: MenuRepository) {
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  })

  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter>
        <MenuEditorPage repository={repository} />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

describe('MenuEditorPage', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })

  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('fa')
  })

  it('shows categories and items with prices in Toman', async () => {
    const repository = createMockMenuRepository()
    renderPage(repository)

    expect(await screen.findByRole('heading', { name: 'Menu editor' })).toBeInTheDocument()
    expect(await screen.findByRole('button', { name: 'Drinks' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Main dishes' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Coffee' })).toBeInTheDocument()
    expect(screen.getByText('120,000 Toman')).toBeInTheDocument()
    expect(screen.getByText('80,000 Toman')).toBeInTheDocument()
  })

  it('reorders items with drag and drop in one request', async () => {
    const repository = createMockMenuRepository()
    const reorderItemsSpy = vi.spyOn(repository, 'reorderItems')
    renderPage(repository)

    const coffee = await screen.findByRole('heading', { name: 'Coffee' })
    const tea = screen.getByRole('heading', { name: 'Tea' })
    const coffeeItem = coffee.closest('li')
    const teaItem = tea.closest('li')

    expect(coffeeItem).not.toBeNull()
    expect(teaItem).not.toBeNull()

    const dataTransfer = {
      effectAllowed: '',
      setData: vi.fn(),
    }

    fireEvent.dragStart(coffeeItem as HTMLLIElement, { dataTransfer })
    fireEvent.dragOver(teaItem as HTMLLIElement, { dataTransfer })
    fireEvent.drop(teaItem as HTMLLIElement, { dataTransfer })

    await waitFor(() =>
      expect(reorderItemsSpy).toHaveBeenCalledWith('demo-venue', 'cat-drinks', [
        'item-tea',
        'item-coffee',
      ]),
    )
    expect(reorderItemsSpy).toHaveBeenCalledTimes(1)
  })

  it('creates an item with locale tabs, Rial price, taxonomy and invalidates the menu query', async () => {
    const repository = createMockMenuRepository()
    const getMenuSpy = vi.spyOn(repository, 'getMenu')
    const createItemSpy = vi.spyOn(repository, 'createItem')
    renderPage(repository)

    fireEvent.click(await screen.findByRole('button', { name: 'Add item' }))

    expect(screen.getByRole('dialog', { name: 'Add item' })).toBeInTheDocument()
    expect(screen.getByRole('tab', { name: /Persian/ })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByRole('tab', { name: /English/ })).toBeInTheDocument()
    expect(screen.queryByRole('tab', { name: /Arabic/ })).not.toBeInTheDocument()

    const persianName = screen.getByLabelText('Name (Persian)')
    expect(persianName).toHaveAttribute('dir', 'rtl')
    expect(persianName).toHaveAttribute('lang', 'fa')
    fireEvent.change(persianName, { target: { value: 'پاستا تست' } })

    fireEvent.click(screen.getByRole('tab', { name: /English/ }))
    const englishName = screen.getByLabelText('Name (English)')
    expect(englishName).toHaveAttribute('dir', 'ltr')
    expect(englishName).toHaveAttribute('lang', 'en')
    fireEvent.change(englishName, { target: { value: 'Test pasta' } })
    fireEvent.change(screen.getByLabelText('Description (English)'), {
      target: { value: 'Creamy pasta' },
    })

    fireEvent.change(screen.getByLabelText('Price (Toman)'), {
      target: { value: '۲۸۰٬۰۰۰' },
    })
    fireEvent.click(screen.getByLabelText("Chef's pick"))
    fireEvent.click(screen.getByLabelText('Vegan'))
    fireEvent.click(screen.getByLabelText('Dairy'))
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(await screen.findByRole('heading', { name: 'Test pasta' })).toBeInTheDocument()
    expect(await screen.findByText('280,000 Toman')).toBeInTheDocument()

    await waitFor(() => expect(createItemSpy).toHaveBeenCalledTimes(1))
    expect(createItemSpy.mock.calls[0][1]).toEqual(
      expect.objectContaining({
        categoryId: 'cat-drinks',
        description: { en: 'Creamy pasta' },
        priceRial: 2_800_000,
        badges: ['chef'],
        dietTags: ['vegan'],
        allergens: ['dairy'],
        isAvailable: true,
      }),
    )
    expect(createItemSpy.mock.calls[0][1].name).toEqual({
      fa: 'پاستا تست',
      en: 'Test pasta',
    })
    await waitFor(() => expect(getMenuSpy.mock.calls.length).toBeGreaterThanOrEqual(2))
  })

  it('reorders categories with the keyboard and saves the full order once', async () => {
    const repository = createMockMenuRepository()
    const reorderSpy = vi.spyOn(repository, 'reorderCategories')
    renderPage(repository)

    await screen.findByRole('button', { name: 'Drinks' })
    fireEvent.click(screen.getByRole('button', { name: 'Move Main dishes up' }))

    await waitFor(() =>
      expect(reorderSpy).toHaveBeenCalledWith('demo-venue', ['cat-mains', 'cat-drinks']),
    )
    expect(reorderSpy).toHaveBeenCalledTimes(1)
    expect(await screen.findByText('Order saved.')).toBeInTheDocument()

    await waitFor(() => {
      const region = screen.getByRole('region', { name: 'Categories' })
      const buttons = within(region)
        .getAllByRole('button')
        .filter((button) => button.getAttribute('aria-pressed') !== null)

      expect(buttons.map((button) => button.textContent)).toEqual(['Main dishes', 'Drinks'])
    })
  })

  it('reorders items with the keyboard and saves the full order once', async () => {
    const repository = createMockMenuRepository()
    const reorderItemsSpy = vi.spyOn(repository, 'reorderItems')
    renderPage(repository)

    await screen.findByRole('heading', { name: 'Coffee' })
    fireEvent.click(screen.getByRole('button', { name: 'Move Tea up' }))

    await waitFor(() =>
      expect(reorderItemsSpy).toHaveBeenCalledWith('demo-venue', 'cat-drinks', [
        'item-tea',
        'item-coffee',
      ]),
    )
    expect(reorderItemsSpy).toHaveBeenCalledTimes(1)
    expect(await screen.findByText('Order saved.')).toBeInTheDocument()
  })

  it('reorders categories with drag and drop in one request', async () => {
    const repository = createMockMenuRepository()
    const reorderSpy = vi.spyOn(repository, 'reorderCategories')
    renderPage(repository)

    const drinks = await screen.findByRole('button', { name: 'Drinks' })
    const mains = screen.getByRole('button', { name: 'Main dishes' })
    const drinksItem = drinks.closest('li')
    const mainsItem = mains.closest('li')

    expect(drinksItem).not.toBeNull()
    expect(mainsItem).not.toBeNull()

    const dataTransfer = {
      effectAllowed: '',
      setData: vi.fn(),
    }

    fireEvent.dragStart(drinksItem as HTMLLIElement, { dataTransfer })
    fireEvent.dragOver(mainsItem as HTMLLIElement, { dataTransfer })
    fireEvent.drop(mainsItem as HTMLLIElement, { dataTransfer })

    await waitFor(() =>
      expect(reorderSpy).toHaveBeenCalledWith('demo-venue', ['cat-mains', 'cat-drinks']),
    )
    expect(reorderSpy).toHaveBeenCalledTimes(1)
  })

  it('shows an empty state when there are no categories', async () => {
    const repository = createMockMenuRepository({
      ...createMenuSeed(),
      categories: [],
      items: [],
    })
    renderPage(repository)

    expect(await screen.findByText('Create your first category')).toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: 'Add category' }).length).toBeGreaterThan(0)
  })

  it('shows the load error and retries from the same page', async () => {
    const seed = createMenuSeed()
    let attempts = 0
    const baseRepository = createMockMenuRepository(seed)
    const repository: MenuRepository = {
      ...baseRepository,
      getMenu: vi.fn(async () => {
        attempts += 1
        if (attempts === 1) {
          throw new Error('offline')
        }
        return seed
      }),
    }
    renderPage(repository)

    expect(await screen.findByText('Could not load the menu')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))

    expect(await screen.findByRole('button', { name: 'Drinks' })).toBeInTheDocument()
    expect(attempts).toBe(2)
  })
})
