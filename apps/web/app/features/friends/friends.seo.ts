import type { HeadTexts, PageHead } from '~/shared/seo/seo'

export function friendsHead({ messages }: HeadTexts): PageHead {
  return messages.friends.seo
}
