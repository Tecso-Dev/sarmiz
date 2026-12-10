import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import Button from '../../components/ui/Button'
import Card from '../../components/ui/Card'
import EmptyState from '../../components/ui/EmptyState'
import Input from '../../components/ui/Input'
import Modal from '../../components/ui/Modal'
import Sheet from '../../components/ui/Sheet'
import Skeleton from '../../components/ui/Skeleton'
import Toast from '../../components/ui/Toast'

function ComponentShowcase() {
  const { t, i18n } = useTranslation()
  const [modalOpen, setModalOpen] = useState(false)
  const [sheetOpen, setSheetOpen] = useState(false)
  const [inputValue, setInputValue] = useState('')
  const [toastVisible, setToastVisible] = useState(false)

  const isPersian = i18n.language.startsWith('fa')

  function toggleLanguage() {
    void i18n.changeLanguage(isPersian ? 'en' : 'fa')
  }

  return (
    <main className="min-h-screen bg-background p-6 font-sans text-text">
      <div className="mx-auto flex max-w-5xl flex-col gap-8">
        <header className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold text-heading">{t('showcase.title')}</h1>
            <p className="mt-2 text-grey-600">{t('showcase.description')}</p>
          </div>

          <Button variant="secondary" onClick={toggleLanguage}>
            {isPersian ? 'English' : 'فارسی'}
          </Button>
        </header>

        <section className="grid gap-6 md:grid-cols-2">
          <Card as="section">
            <h2 className="mb-4 text-lg font-bold">{t('showcase.button')}</h2>

            <div className="flex flex-wrap gap-3">
              <Button>{t('showcase.primary')}</Button>
              <Button variant="secondary">{t('showcase.secondary')}</Button>
              <Button disabled>{t('showcase.disabled')}</Button>
            </div>
          </Card>

          <Card as="section">
            <h2 className="mb-4 text-lg font-bold">{t('showcase.input')}</h2>

            <Input
              label={t('showcase.inputLabel')}
              placeholder={t('showcase.inputPlaceholder')}
              value={inputValue}
              onChange={(event) => setInputValue(event.target.value)}
              hint={t('showcase.inputHint')}
            />
          </Card>

          <Card as="section">
            <h2 className="mb-4 text-lg font-bold">{t('showcase.card')}</h2>

            <p>{t('showcase.cardDescription')}</p>
          </Card>

          <Card as="section">
            <h2 className="mb-4 text-lg font-bold">{t('showcase.dialogs')}</h2>

            <div className="flex flex-wrap gap-3">
              <Button onClick={() => setModalOpen(true)}>{t('showcase.openModal')}</Button>

              <Button variant="secondary" onClick={() => setSheetOpen(true)}>
                {t('showcase.openSheet')}
              </Button>
            </div>
          </Card>

          <Card as="section">
            <h2 className="mb-4 text-lg font-bold">{t('showcase.toast')}</h2>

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
            <h2 className="mb-4 text-lg font-bold">{t('showcase.skeleton')}</h2>

            <div className="flex flex-col gap-3">
              <Skeleton width="70%" height="20px" />
              <Skeleton width="100%" height="16px" />
              <Skeleton width="45%" height="16px" />
              <Skeleton shape="circle" width="48px" height="48px" />
            </div>
          </Card>

          <Card as="section">
            <h2 className="mb-4 text-lg font-bold">{t('showcase.emptyState')}</h2>

            <EmptyState
              title={t('showcase.emptyTitle')}
              description={t('showcase.emptyDescription')}
            />
          </Card>
        </section>
      </div>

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
    </main>
  )
}

export default ComponentShowcase
