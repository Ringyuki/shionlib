import type { ScrollAreaHandle } from '@hina-ui/react'
import { useCallback, useEffect, useRef, useState } from 'react'
import { railPage, railReach, type RailView } from './rail-page'

function viewOf(viewport: HTMLElement, list: HTMLElement): RailView {
  const origin = viewport.getBoundingClientRect().left - viewport.scrollLeft
  return {
    offset: viewport.scrollLeft,
    width: viewport.clientWidth,
    extent: viewport.scrollWidth,
    items: Array.from(list.children, item => {
      const box = item.getBoundingClientRect()
      return { start: box.left - origin, end: box.right - origin }
    }),
  }
}

export function useRailPage() {
  const rail = useRef<ScrollAreaHandle>(null)
  const list = useRef<HTMLElement>(null)
  const [reach, setReach] = useState({ canPrev: false, canNext: false })
  const read = useCallback(() => {
    const viewport = rail.current?.viewport
    return viewport === undefined || list.current === null
      ? undefined
      : { viewport, view: viewOf(viewport, list.current) }
  }, [])
  const follow = useCallback(() => {
    const current = read()
    if (current !== undefined) setReach(railReach(current.view))
  }, [read])

  useEffect(() => {
    const observer = new ResizeObserver(follow)
    let frame = requestAnimationFrame(function attach() {
      const viewport = rail.current?.viewport
      if (viewport === undefined || list.current === null) {
        frame = requestAnimationFrame(attach)
        return
      }
      observer.observe(viewport)
      observer.observe(list.current)
    })
    return () => {
      cancelAnimationFrame(frame)
      observer.disconnect()
    }
  }, [follow])

  const turn = (direction: 'prev' | 'next') => {
    const current = read()
    if (current === undefined) return
    const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    current.viewport.scrollTo({
      left: railPage(direction, current.view),
      behavior: still ? 'auto' : 'smooth',
    })
  }

  return {
    rail,
    list,
    ...reach,
    follow,
    prev: () => turn('prev'),
    next: () => turn('next'),
  }
}
