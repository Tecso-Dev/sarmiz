import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import Button from '../../components/ui/Button'
import Input from '../../components/ui/Input'

function CreateVenueForm() {
  const { t } = useTranslation()
  const [name, setName] = useState('')
  const [created, setCreated] = useState(false)

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault()
        if (name.trim()) {
          setCreated(true)
        }
      }}
    >
      <Input
        label={t('createVenue.name')}
        value={name}
        onChange={(event) => {
          setName(event.target.value)
          setCreated(false)
        }}
        required
      />

      <Button type="submit">{t('createVenue.submit')}</Button>

      {created && <p role="status">{t('createVenue.success')}</p>}
    </form>
  )
}

export default CreateVenueForm
