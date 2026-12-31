import { describe, expect, it } from 'vitest'
import { loginReturnPath } from './returnTo'

describe('loginReturnPath', () => {
  it('returns the original path with query and hash', () => {
    expect(
      loginReturnPath({
        from: { pathname: '/panel/kitchen', search: '?tab=1', hash: '#orders' },
      }),
    ).toBe('/panel/kitchen?tab=1#orders')
  })

  it.each([
    undefined,
    null,
    {},
    { from: null },
    { from: { pathname: 'https://evil.example' } },
    { from: { pathname: '//evil.example' } },
  ])('falls back to the panel for %s', (state) => {
    expect(loginReturnPath(state)).toBe('/panel')
  })

  it('drops malformed search and hash values', () => {
    expect(loginReturnPath({ from: { pathname: '/panel', search: 'bad', hash: 'bad' } })).toBe(
      '/panel',
    )
  })
})
