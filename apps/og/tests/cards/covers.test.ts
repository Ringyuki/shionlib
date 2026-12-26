import { describe, expect, it } from 'bun:test'
import { coverOf } from '../../src/cards/covers'
import type { Cover } from '../../src/services/catalog'

const cover = (overrides: Partial<Cover>): Cover => ({
  type: 'dig',
  url: 'https://images.example/a.webp',
  dims: [500, 700],
  sexual: 0,
  violence: 0,
  masked: false,
  ...overrides,
})

describe('coverOf', () => {
  it('shows the first cover, the one the catalog source shows, whatever its type', () => {
    const chosen = coverOf([cover({ url: 'first' }), cover({ type: 'pkgfront', url: 'front' })])
    expect(chosen?.src).toBe('first')
  })

  it('never shows a rated cover that the API did not mask', () => {
    expect(coverOf([cover({ sexual: 1 })])).toBeUndefined()
    expect(coverOf([cover({ violence: 2 }), cover({ url: 'safe' })])?.src).toBe('safe')
  })

  it('shows a masked cover and says so', () => {
    expect(coverOf([cover({ sexual: 2, masked: true, url: 'blurred' })])).toEqual({
      src: 'blurred',
      dims: [500, 700],
      masked: true,
    })
  })
})
