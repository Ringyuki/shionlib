import { createFormatter, createTranslator } from 'use-intl/core'
import type { HeadTexts, PageHead } from '~/shared/seo/seo'
import { monthStart, type ReleaseMonth } from './release'

export function releasesHead(
  { month }: { month: ReleaseMonth },
  { locale, messages }: HeadTexts,
): PageHead {
  const t = createTranslator({ locale, messages, namespace: 'release.seo' })
  const format = createFormatter({ locale, timeZone: 'UTC' })
  const named = format.dateTime(monthStart(month), { year: 'numeric', month: 'long' })
  return {
    title: t('title', { month: named }),
    description: t('description', { month: named }),
  }
}
