export interface ApiErrorResponse {
  error: {
    code: string
    message: string
    fields?: Record<string, string[]>
    request_id?: string
  }
}

export class ApiError extends Error {
  readonly code: string
  readonly status: number
  readonly fields?: Record<string, string[]>
  readonly requestId?: string

  constructor(response: ApiErrorResponse, status: number) {
    super(response.error.message)

    this.name = 'ApiError'
    this.code = response.error.code
    this.status = status
    this.fields = response.error.fields
    this.requestId = response.error.request_id
  }
}
