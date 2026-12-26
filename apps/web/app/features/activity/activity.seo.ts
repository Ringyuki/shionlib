import type { HeadTexts, PageHead } from '~/shared/seo/seo'

export function activityHead({ messages }: HeadTexts): PageHead {
  return messages.activity.seo
}
