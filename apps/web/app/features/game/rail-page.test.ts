import { describe, expect, it } from 'vitest'
import { railPage, railReach, type RailView } from './rail-page'

const card = 352
const gap = 12
const inset = 8

function rail(count: number, offset: number, width = 1152): RailView {
  const items = Array.from({ length: count }, (_, index) => {
    const start = inset + index * (card + gap)
    return { start, end: start + card }
  })
  return { offset, width, extent: inset * 2 + count * card + (count - 1) * gap, items }
}

describe('railPage', () => {
  it('brings the first card that is cut off to the start', () => {
    expect(railPage('next', rail(9, 0))).toBe(3 * (card + gap))
  })

  it('stops at the end of the rail', () => {
    const view = rail(4, 0)
    expect(railPage('next', view)).toBe(view.extent - view.width)
  })

  it('goes back by the cards that fit before the first card shown', () => {
    expect(railPage('prev', rail(12, 6 * (card + gap)))).toBe(3 * (card + gap))
  })

  it('goes back to the start when fewer cards are left before it', () => {
    expect(railPage('prev', rail(9, 2 * (card + gap)))).toBe(0)
  })

  it('aligns to a card after the rail was scrolled by hand', () => {
    expect(railPage('next', rail(9, 100))).toBe(3 * (card + gap))
  })
})

describe('railReach', () => {
  it('can only go forward at the start and only back at the end', () => {
    expect(railReach(rail(9, 0))).toEqual({ canPrev: false, canNext: true })
    const view = rail(9, 0)
    expect(railReach({ ...view, offset: view.extent - view.width })).toEqual({
      canPrev: true,
      canNext: false,
    })
  })

  it('offers neither when every card fits', () => {
    expect(railReach(rail(2, 0))).toEqual({ canPrev: false, canNext: false })
  })
})
