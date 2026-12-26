import type { HeadTexts, PageHead } from '~/shared/seo/seo'

export function sponsorHead({ messages }: HeadTexts): PageHead {
  return messages.sponsor.seo
}
