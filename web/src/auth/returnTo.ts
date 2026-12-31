const FALLBACK_PATH = '/panel'

type LocationLike = {
  pathname?: unknown
  search?: unknown
  hash?: unknown
}

function isSafeInternalPath(pathname: string): boolean {
  return pathname.startsWith('/') && !pathname.startsWith('//')
}

export function loginReturnPath(state: unknown): string {
  if (typeof state !== 'object' || state === null || !('from' in state)) {
    return FALLBACK_PATH
  }

  const from = (state as { from?: unknown }).from

  if (typeof from !== 'object' || from === null) {
    return FALLBACK_PATH
  }

  const { pathname, search, hash } = from as LocationLike

  if (typeof pathname !== 'string' || !isSafeInternalPath(pathname)) {
    return FALLBACK_PATH
  }

  const safeSearch = typeof search === 'string' && search.startsWith('?') ? search : ''
  const safeHash = typeof hash === 'string' && hash.startsWith('#') ? hash : ''

  return `${pathname}${safeSearch}${safeHash}`
}
