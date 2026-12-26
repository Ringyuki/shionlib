import { Text } from '@hina-ui/react'
import { useFormatter, useLocale, useTranslations } from 'use-intl'
import { GameRail, type GameSummary } from '~/features/game'
import { sitePaths } from '~/features/shell'
import type { Block } from '../home'
import { BlockFailure } from './block-failure'

export function MonthReleases({ month, block }: { month: number; block: Block<GameSummary[]> }) {
  const t = useTranslations('home')
  const locale = useLocale()
  const format = useFormatter()
  return (
    <GameRail
      heading={t('releases', {
        month: format.dateTime(new Date(Date.UTC(2000, month - 1, 1)), {
          month: 'long',
          timeZone: 'UTC',
        }),
      })}
      games={block.ok ? block.data : []}
      more={{ label: t('allReleases'), to: sitePaths(locale).releases }}
      empty={block.ok ? <Text tone="muted">{t('noReleases')}</Text> : <BlockFailure />}
    />
  )
}
