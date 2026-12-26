export const entryLink = 'hn-interactive hn-state-layer hn-press-none relative isolate rounded-lg'

export const entryList = {
  frame: 'scroll-mt-4 px-1 pt-1 pb-4 sm:px-3 sm:pt-2',
  item: 'py-px',
} as const

export const entryCard = {
  cover: 'absolute inset-0 rounded-[inherit]',
  link: `${entryLink} size-full rounded-[inherit]`,
  content:
    'pointer-events-none relative [&_:is(a,button,[role=button],[tabindex])]:pointer-events-auto',
} as const
