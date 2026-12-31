import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import Button from '../../components/ui/Button'
import Input from '../../components/ui/Input'

type CreateVenueFormProps = {
  onCreated: (name: string) => void
}

function CreateVenueForm({ onCreated }: CreateVenueFormProps) {
  const { t } = useTranslation()
  const [name, setName] = useState('')
  const [hasError, setHasError] = useState(false)

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    const normalizedName = name.trim()

    if (!normalizedName) {
      setHasError(true)
      return
    }

    setHasError(false)
    onCreated(normalizedName)
  }

  return (
    <form className="flex flex-col gap-4" onSubmit={handleSubmit} noValidate>
      <Input
        label={t('createVenue.name')}
        value={name}
        error={hasError ? t('createVenue.nameRequired') : undefined}
        onChange={(event) => {
          setName(event.target.value)
          setHasError(false)
        }}
        required
      />

      <Button type="submit">{t('createVenue.submit')}</Button>
    </form>
  )
}

export default CreateVenueForm
