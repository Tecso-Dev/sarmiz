import '@testing-library/jest-dom/vitest'
import { beforeAll } from 'vitest'
import '../i18n/config'

beforeAll(() => {
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true
  }

  HTMLDialogElement.prototype.close = function () {
    this.open = false
    this.dispatchEvent(new Event('close'))
  }
})
