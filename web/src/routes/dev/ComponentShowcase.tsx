import { useState } from 'react'
import i18n from '../../i18n/config'
import Button from '../../components/ui/Button'
import Card from '../../components/ui/Card'
import EmptyState from '../../components/ui/EmptyState'
import Input from '../../components/ui/Input'
import Modal from '../../components/ui/Modal'
import Sheet from '../../components/ui/Sheet'
import Skeleton from '../../components/ui/Skeleton'
import Toast from '../../components/ui/Toast'

type ShowcaseColumnProps = {
  language: 'fa' | 'en'
}

function ShowcaseColumn({ language }: ShowcaseColumnProps) {
  const t = i18n.getFixedT(language)
  const [modalOpen, setModalOpen] = useState(false)
  const [sheetOpen, setSheetOpen] = useState(false)
  const [inputValue, setInputValue] = useState('')
  const [toastVisible, setToastVisible] = useState(false)

  return (
    <div dir={language === 'fa' ? 'rtl' : 'ltr'} lang={language}>
      <header className="mb-6">
        <h2 className="text-xl font-bold text-heading">{t('showcase.title')}</h2>
        <p className="mt-2 text-grey-600">{t('showcase.description')}</p>
      </header>

      <section className="grid gap-6">
        <Card as="section">
          <h3 className="mb-4 text-lg font-bold">{t('showcase.button')}</h3>

          <div className="flex flex-wrap gap-3">
            <Button>{t('showcase.primary')}</Button>
            <Button variant="secondary">{t('showcase.secondary')}</Button>
            <Button disabled>{t('showcase.disabled')}</Button>
          </div>
        </Card>

        <Card as="section">
          <h3 className="mb-4 text-lg font-bold">{t('showcase.input')}</h3>

          <Input
            label={t('showcase.inputLabel')}
            placeholder={t('showcase.inputPlaceholder')}
            value={inputValue}
            onChange={(event) => setInputValue(event.target.value)}
            hint={t('showcase.inputHint')}
          />
        </Card>

        <Card as="section">
          <h3 className="mb-4 text-lg font-bold">{t('showcase.card')}</h3>

          <p>{t('showcase.cardDescription')}</p>
        </Card>

        <Card as="section">
          <h3 className="mb-4 text-lg font-bold">{t('showcase.dialogs')}</h3>

          <div className="flex flex-wrap gap-3">
            <Button onClick={() => setModalOpen(true)}>{t('showcase.openModal')}</Button>

            <Button variant="secondary" onClick={() => setSheetOpen(true)}>
              {t('showcase.openSheet')}
            </Button>
          </div>
        </Card>

        <Card as="section">
          <h3 className="mb-4 text-lg font-bold">{t('showcase.toast')}</h3>

          <Button onClick={() => setToastVisible(true)}>{t('showcase.showToast')}</Button>

          {toastVisible && (
            <div className="mt-4">
              <Toast
                message={t('showcase.toastMessage')}
                variant="success"
                closeLabel={t('showcase.close')}
                onClose={() => setToastVisible(false)}
              />
            </div>
          )}
        </Card>

        <Card as="section">
          <h3 className="mb-4 text-lg font-bold">{t('showcase.skeleton')}</h3>

          <div className="flex flex-col gap-3">
            <Skeleton width="70%" height="20px" />
            <Skeleton width="100%" height="16px" />
            <Skeleton width="45%" height="16px" />
            <Skeleton shape="circle" width="48px" height="48px" />
          </div>
        </Card>

        <Card as="section">
          <h3 className="mb-4 text-lg font-bold">{t('showcase.emptyState')}</h3>

          <EmptyState
            title={t('showcase.emptyTitle')}
            description={t('showcase.emptyDescription')}
          />
        </Card>
      </section>

      <Modal
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        title={t('showcase.modalTitle')}
        closeLabel={t('showcase.close')}
      >
        <p>{t('showcase.modalDescription')}</p>
      </Modal>

      <Sheet
        open={sheetOpen}
        onClose={() => setSheetOpen(false)}
        title={t('showcase.sheetTitle')}
        closeLabel={t('showcase.close')}
      >
        <p>{t('showcase.sheetDescription')}</p>
      </Sheet>
    </div>
  )
}

function ComponentShowcase() {
  return (
    <main className="min-h-screen bg-background p-6 font-sans text-text">
      <div className="mx-auto max-w-7xl">
        <h1 className="mb-8 text-2xl font-bold text-heading">Sarmiz UI Components</h1>

        <div className="grid grid-cols-1 items-start gap-8 md:grid-cols-2">
          <ShowcaseColumn language="fa" />
          <ShowcaseColumn language="en" />
        </div>
      </div>
    </main>
  )
}

export default ComponentShowcase
