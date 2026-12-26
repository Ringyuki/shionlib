import { expect, it } from 'vitest'
import { messages } from '~/messages/zh'
import { releasesHead } from './release.seo'

it('names the month it lists', () => {
  const head = releasesHead({ month: { year: 2026, month: 12 } }, { locale: 'zh', messages })
  expect(head.title).toBe('2026年12月 Galgame 新作发售表')
  expect(head.description).toBe(
    '2026年12月发售的 Galgame 新作，按发售日期排列，可查看每部作品的资料与下载资源。',
  )
})
