import { Grid, IconButton, Inline, ScrollArea, Stack, Text } from '@hina-ui/react'
import { ChevronLeft, ChevronRight } from 'lucide-react'
import { useFormatter, useLocale, useTranslations } from 'use-intl'
import { GameCard, gameCardMin, type GameSummary } from '~/features/game'
import { sitePaths } from '~/features/shell'
import type { Block } from '../home'
import { useRailPage } from '../use-rail-page'
import { BlockFailure } from './block-failure'
import { SectionHeader } from './section-header'

export function MonthReleases({ month, block }: { month: number; block: Block<GameSummary[]> }) {
  const t = useTranslations('home')
  const locale = useLocale()
  const format = useFormatter()
  const { rail, list, canPrev, canNext, follow, prev, next } = useRailPage()
  const title = t('releases', {
    month: format.dateTime(new Date(Date.UTC(2000, month - 1, 1)), {
      month: 'long',
      timeZone: 'UTC',
    }),
  })
  return (
    <Stack as="section" gap="md">
      <SectionHeader
        heading={title}
        controls={
          (canPrev || canNext) && (
            <Inline gap="xs" align="center" wrap={false}>
              <IconButton
                variant="soft"
                size="sm"
                pill
                label={t('previous')}
                disabled={!canPrev}
                onClick={prev}
              >
                <ChevronLeft />
              </IconButton>
              <IconButton
                variant="soft"
                size="sm"
                pill
                label={t('next')}
                disabled={!canNext}
                onClick={next}
              >
                <ChevronRight />
              </IconButton>
            </Inline>
          )
        }
        more={{ label: t('allReleases'), to: sitePaths(locale).releases }}
      />
      {!block.ok ? (
        <BlockFailure />
      ) : block.data.length === 0 ? (
        <Text tone="muted">{t('noReleases')}</Text>
      ) : (
        <ScrollArea ref={rail} direction="horizontal" className="-m-2" onScrollCapture={follow}>
          <Grid
            ref={list}
            as="ul"
            aria-label={title}
            className="w-max grid-flow-col grid-cols-none p-2"
            style={{ gridAutoColumns: `min(${gameCardMin}, 85vw)` }}
          >
            {block.data.map(game => (
              <Stack as="li" key={game.id}>
                <GameCard game={game} />
              </Stack>
            ))}
          </Grid>
        </ScrollArea>
      )}
    </Stack>
  )
}
