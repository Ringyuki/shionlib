import { DataList, Stack } from '@hina-ui/react'
import { useLocale, useTranslations } from 'use-intl'
import { GameCard, gameCardMin, type GameSummary } from '~/features/game'
import { sitePaths } from '~/features/shell'
import { SectionHeader } from '~/shared/ui/section-header'
import type { Block } from '../home'
import { BlockFailure } from './block-failure'

export function HotGames({ block }: { block: Block<GameSummary[]> }) {
  const t = useTranslations('home')
  const locale = useLocale()
  return (
    <Stack as="section" gap="md">
      <SectionHeader
        heading={t('hot')}
        more={{ label: t('library'), to: sitePaths(locale).games }}
      />
      {block.ok ? (
        <DataList items={block.data} itemKey="id" layout="grid" gridMin={gameCardMin} gridGap="md">
          {({ item }) => <GameCard game={item} />}
        </DataList>
      ) : (
        <BlockFailure />
      )}
    </Stack>
  )
}
