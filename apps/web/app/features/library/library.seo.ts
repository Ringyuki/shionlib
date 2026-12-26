import type { HeadTexts, PageHead } from '~/shared/seo/seo'

export function libraryHead({ messages }: HeadTexts): PageHead {
  return messages.library.seo
}
