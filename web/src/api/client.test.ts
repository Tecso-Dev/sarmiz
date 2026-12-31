import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from './ApiError'
import { apiRequest } from './client'

function mockFetch(response: Response) {
  const fetchMock = vi.fn().mockResolvedValue(response)
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

describe('apiRequest', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('returns the typed JSON response', async () => {
    mockFetch(
      new Response(JSON.stringify({ order: { id: 'order-1' } }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    )

    const result = await apiRequest('get', '/api/v1/public/orders/{order_id}', {
      pathParams: { order_id: 'order-1' },
    })

    expect(result.order?.id).toBe('order-1')
  })

  it('sends cookies, path params, query params, and JSON body', async () => {
    const fetchMock = mockFetch(
      new Response(JSON.stringify({ example: { id: 'example-1' } }), { status: 200 }),
    )

    await apiRequest('post', '/api/v1/example', {
      body: { name: 'demo' },
      headers: { 'X-Requested-With': 'test' },
    })

    expect(fetchMock).toHaveBeenCalledOnce()
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]

    expect(url).toBe('/api/v1/example')
    expect(init.credentials).toBe('include')
    expect(init.method).toBe('POST')
    expect(init.body).toBe(JSON.stringify({ name: 'demo' }))

    const headers = init.headers as Headers
    expect(headers.get('Accept')).toBe('application/json')
    expect(headers.get('Content-Type')).toBe('application/json')
    expect(headers.get('X-Requested-With')).toBe('test')
  })

  it('serializes repeated query parameters and encodes path segments', async () => {
    const fetchMock = mockFetch(new Response(JSON.stringify({ items: [] }), { status: 200 }))

    await apiRequest('get', '/api/v1/venues/{venue_id}/orders', {
      pathParams: { venue_id: 'venue/1' },
      query: { limit: 10, status: ['pending', 'ready'] },
    })

    const [url] = fetchMock.mock.calls[0] as [string]

    expect(url).toBe('/api/v1/venues/venue%2F1/orders?limit=10&status=pending&status=ready')
  })

  it('throws ApiError for failed responses', async () => {
    mockFetch(
      new Response(
        JSON.stringify({
          error: {
            code: 'not_found',
            message: 'Order not found',
            request_id: 'request-1',
          },
        }),
        { status: 404 },
      ),
    )

    await expect(
      apiRequest('get', '/api/v1/public/orders/{order_id}', {
        pathParams: { order_id: 'missing' },
      }),
    ).rejects.toBeInstanceOf(ApiError)
  })

  it('returns undefined for a 204 response', async () => {
    mockFetch(new Response(null, { status: 204 }))

    const result = await apiRequest('get', '/api/v1/example/{name}', {
      pathParams: { name: 'demo' },
    })

    expect(result).toBeUndefined()
  })

  it('fails before fetching when a path parameter is missing', async () => {
    const fetchMock = mockFetch(new Response(JSON.stringify({}), { status: 200 }))

    // @ts-expect-error pathParams is required for this operation.
    await expect(apiRequest('get', '/api/v1/example/{name}')).rejects.toThrow(
      'Missing path parameter: name',
    )
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('maps a network failure to an unavailable ApiError', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))

    const error: unknown = await apiRequest('get', '/api/v1/public/orders/{order_id}', {
      pathParams: { order_id: 'order-1' },
    }).catch((caught: unknown) => caught)

    if (!(error instanceof ApiError)) {
      throw new Error('expected ApiError')
    }

    expect(error.code).toBe('unavailable')
    expect(error.status).toBe(503)
  })

  it('does not convert an aborted request to unavailable', async () => {
    const abortError = new DOMException('Aborted', 'AbortError')
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(abortError))

    await expect(
      apiRequest('get', '/api/v1/public/orders/{order_id}', {
        pathParams: { order_id: 'order-1' },
      }),
    ).rejects.toBe(abortError)
  })
})
