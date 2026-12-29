import type { paths } from './generated/schema'
import { ApiError } from './ApiError'
import { toApiError } from './toApiError'

type ApiMethod = 'get' | 'post' | 'put' | 'patch' | 'delete'

type OperationFor<P extends keyof paths, M extends ApiMethod> = P extends keyof paths
  ? M extends keyof paths[P]
    ? NonNullable<paths[P][M]>
    : never
  : never

type PathsForMethod<M extends ApiMethod> = {
  [P in keyof paths]: [OperationFor<P, M>] extends [never] ? never : P
}[keyof paths]

type PathParamsOf<Op> = Op extends { parameters: { path: infer Params } }
  ? NonNullable<Params>
  : never

type QueryParamsOf<Op> = Op extends { parameters: { query?: infer Params } }
  ? NonNullable<Params>
  : never

type BodyOf<Op> = Op extends { requestBody: { content: { 'application/json': infer Body } } }
  ? Body
  : never

type JsonBody<Content> = Content extends { '*/*': infer Body }
  ? Body
  : Content extends { 'application/json': infer Body }
    ? Body
    : never

type ResponseOf<Op> = Op extends { responses: { 200: { content: infer Content } } }
  ? JsonBody<Content>
  : Op extends { responses: { 201: { content: infer Content } } }
    ? JsonBody<Content>
    : Op extends { responses: { 202: { content: infer Content } } }
      ? JsonBody<Content>
      : Op extends { responses: { 204: unknown } }
        ? undefined
        : never

type PathOptions<Op> = [PathParamsOf<Op>] extends [never]
  ? { pathParams?: undefined }
  : { pathParams: PathParamsOf<Op> }

type BodyOptions<Op> = [BodyOf<Op>] extends [never] ? { body?: undefined } : { body: BodyOf<Op> }

export type ApiRequestOptions<Op> = PathOptions<Op> &
  BodyOptions<Op> & {
    query?: QueryParamsOf<Op>
    headers?: HeadersInit
    signal?: AbortSignal
  }

type OptionsArgs<Op> = [PathParamsOf<Op>] extends [never]
  ? [BodyOf<Op>] extends [never]
    ? [options?: ApiRequestOptions<Op>]
    : [options: ApiRequestOptions<Op>]
  : [options: ApiRequestOptions<Op>]

type RuntimeRequestOptions = {
  pathParams?: Record<string, unknown>
  query?: Record<string, unknown>
  body?: unknown
  headers?: HeadersInit
  signal?: AbortSignal
}

function buildUrl(
  path: string,
  pathParams?: Record<string, unknown>,
  query?: Record<string, unknown>,
): string {
  const resolvedPath = path.replace(/\{([^}]+)\}/g, (_match, key: string) => {
    const value = pathParams?.[key]

    if (value === undefined || value === null) {
      throw new Error(`Missing path parameter: ${key}`)
    }

    return encodeURIComponent(String(value))
  })

  if (!query) {
    return resolvedPath
  }

  const search = new URLSearchParams()

  for (const [key, value] of Object.entries(query)) {
    if (value === undefined || value === null) {
      continue
    }

    if (Array.isArray(value)) {
      for (const item of value) {
        search.append(key, String(item))
      }
    } else {
      search.append(key, String(value))
    }
  }

  const queryString = search.toString()
  return queryString ? `${resolvedPath}?${queryString}` : resolvedPath
}

export async function apiRequest<M extends ApiMethod, P extends PathsForMethod<M>>(
  method: M,
  path: P,
  ...[options]: OptionsArgs<OperationFor<P, M>>
): Promise<ResponseOf<OperationFor<P, M>>> {
  const runtimeOptions = (options ?? {}) as unknown as RuntimeRequestOptions
  const headers = new Headers(runtimeOptions.headers)
  const body = runtimeOptions.body === undefined ? undefined : JSON.stringify(runtimeOptions.body)

  if (!headers.has('Accept')) {
    headers.set('Accept', 'application/json')
  }

  if (body !== undefined && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  let response: Response

  try {
    response = await fetch(buildUrl(path, runtimeOptions.pathParams, runtimeOptions.query), {
      method: method.toUpperCase(),
      headers,
      body,
      credentials: 'include',
      signal: runtimeOptions.signal,
    })
  } catch (error) {
    if (error instanceof TypeError) {
      throw new ApiError(
        { error: { code: 'unavailable', message: 'Network unavailable' } },
        0,
      )
    }

    throw error
  }

  if (!response.ok) {
    throw await toApiError(response)
  }

  if (response.status === 204) {
    return undefined as ResponseOf<OperationFor<P, M>>
  }

  const text = await response.text()

  if (!text) {
    return undefined as ResponseOf<OperationFor<P, M>>
  }

  const parsed: unknown = JSON.parse(text)
  return parsed as ResponseOf<OperationFor<P, M>>
}
