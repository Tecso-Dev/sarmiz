
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

type Category = 'drinks' | 'mainCourses' | 'desserts'

type Product = {
  id: number
  name: string
  price: number
  category: Category
  available: boolean
}

function PanelPage() {
  const { t } = useTranslation()

  const categories: Category[] = ['drinks', 'mainCourses', 'desserts']

  const [products, setProducts] = useState<Product[]>([
    {
      id: 1,
      name: t('sampleAmericano'),
      price: 120000,
      category: 'drinks',
      available: true,
    },
    {
      id: 2,
      name: t('sampleSaffronTea'),
      price: 80000,
      category: 'drinks',
      available: true,
    },
    {
      id: 3,
      name: t('sampleChocolateCake'),
      price: 150000,
      category: 'desserts',
      available: false,
    },
  ])

  const [selectedCategory, setSelectedCategory] = useState<
    Category | 'all'
  >('all')

  const [name, setName] = useState('')
  const [price, setPrice] = useState('')

  const visibleProducts =
    selectedCategory === 'all'
      ? products
      : products.filter(
          (product) => product.category === selectedCategory,
        )

  function handleAddProduct() {
    const trimmedName = name.trim()
    const numericPrice = Number(price)

    if (
      !trimmedName ||
      !Number.isSafeInteger(numericPrice) ||
      numericPrice <= 0
    ) {
      return
    }

    const newProduct: Product = {
      id: Date.now(),
      name: trimmedName,
      price: numericPrice,
      category:
        selectedCategory === 'all' ? 'drinks' : selectedCategory,
      available: true,
    }

    setProducts((currentProducts) => [
      ...currentProducts,
      newProduct,
    ])

    setName('')
    setPrice('')
  }

  return (
    <main className="min-h-screen bg-[var(--color-background)] p-6 text-[var(--color-text)]">
      <div className="mx-auto max-w-5xl space-y-8">
        <header className="space-y-2">
          <h1 className="text-3xl font-bold">
            {t('menuEditorTitle')}
          </h1>
          <p className="text-sm opacity-70">
            {t('menuEditorDescription')}
          </p>
        </header>

        <section className="space-y-3">
          <h2 className="text-xl font-bold">{t('categories')}</h2>

          <div className="flex flex-wrap gap-2">
            <button
              type="button"
              onClick={() => setSelectedCategory('all')}
              className={`rounded-lg border px-4 py-2 ${
                selectedCategory === 'all'
                  ? 'border-[var(--color-saffron)] bg-[var(--color-saffron)]'
                  : 'border-[var(--color-border)]'
              }`}
            >
              {t('allCategories')}
            </button>

            {categories.map((category) => (
              <button
                key={category}
                type="button"
                onClick={() => setSelectedCategory(category)}
                className={`rounded-lg border px-4 py-2 ${
                  selectedCategory === category
                    ? 'border-[var(--color-saffron)] bg-[var(--color-saffron)]'
                    : 'border-[var(--color-border)]'
                }`}
              >
                {t(category)}
              </button>
            ))}
          </div>
        </section>

        <section className="space-y-4">
          <h2 className="text-xl font-bold">{t('products')}</h2>

          <div className="grid gap-3 sm:grid-cols-2">
            {visibleProducts.map((product) => (
              <article
                key={product.id}
                className="flex items-center justify-between rounded-xl border border-[var(--color-border)] bg-white p-4"
              >
                <div className="space-y-1">
                  <h3 className="font-bold">{product.name}</h3>
                  <p className="text-sm opacity-70">
                    {product.price.toLocaleString()} {t('priceUnit')}
                  </p>
                </div>

                <span
                  className={`rounded-full px-3 py-1 text-sm ${
                    product.available
                      ? 'bg-green-100 text-green-800'
                      : 'bg-orange-100 text-orange-800'
                  }`}
                >
                  {product.available
                    ? t('available')
                    : t('unavailable')}
                </span>
              </article>
            ))}
          </div>

          {visibleProducts.length === 0 && (
            <p className="text-sm opacity-70">
              {t('emptyProducts')}
            </p>
          )}
        </section>

        <section className="space-y-4 rounded-xl border border-[var(--color-border)] p-5">
          <h2 className="text-xl font-bold">{t('addProduct')}</h2>

          <div className="grid gap-4 sm:grid-cols-2">
            <label className="space-y-2">
              <span className="block text-sm font-medium">
                {t('productName')}
              </span>
              <input
                value={name}
                onChange={(event) => setName(event.target.value)}
                placeholder={t('productNamePlaceholder')}
                className="w-full rounded-lg border border-[var(--color-border)] bg-white p-3"
              />
            </label>

            <label className="space-y-2">
              <span className="block text-sm font-medium">
                {t('productPrice')}
              </span>
              <input
                type="number"
                min="1"
                step="1"
                value={price}
                onChange={(event) => setPrice(event.target.value)}
                placeholder={t('productPricePlaceholder')}
                className="w-full rounded-lg border border-[var(--color-border)] bg-white p-3"
              />
            </label>
          </div>

          <button
            type="button"
            onClick={handleAddProduct}
            disabled={!name.trim() || !price.trim()}
            className="rounded-lg bg-[var(--color-saffron)] px-6 py-3 font-bold disabled:cursor-not-allowed disabled:opacity-50"
          >
            {t('addProduct')}
          </button>
        </section>
      </div>
    </main>
  )
}

export default PanelPage
