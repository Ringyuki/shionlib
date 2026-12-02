export type RailSpan = { start: number; end: number }

export type RailView = {
  offset: number
  width: number
  extent: number
  items: readonly RailSpan[]
}

const tolerance = 1

export function railReach({ offset, width, extent }: RailView) {
  return { canPrev: offset > tolerance, canNext: offset + width < extent - tolerance }
}

export function railPage(direction: 'prev' | 'next', view: RailView): number {
  const { offset, width, extent, items } = view
  const [first] = items
  if (first === undefined) return offset
  const inset = first.start
  const last = Math.max(0, extent - width)
  const alignTo = (item: RailSpan) => Math.min(last, Math.max(0, item.start - inset))
  if (direction === 'next') {
    const cut = items.find(item => item.end > offset + width - inset + tolerance)
    return cut === undefined ? last : alignTo(cut)
  }
  const shown = items.findIndex(item => item.start >= offset + inset - tolerance)
  const before = items[shown - 1]
  if (before === undefined) return 0
  const from = before.end + inset - width
  const start = items.find(item => item.start - inset >= from - tolerance)
  return start === undefined ? 0 : alignTo(start)
}
