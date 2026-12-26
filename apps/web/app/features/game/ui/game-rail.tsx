import { Grid, IconButton, Inline, ScrollArea, Stack } from '@hina-ui/react'
import { ChevronLeft, ChevronRight } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslations } from 'use-intl'
import { SectionHeader } from '~/shared/ui/section-header'
import type { GameSummary } from '../game'
import { useRailPage } from '../use-rail-page'
import { GameCard, gameCardMin } from './game-card'

type GameRailProps = {
  heading: string
  games: readonly GameSummary[]
  noteOf?: (game: GameSummary) => ReactNode
  more?: { label: string; to: string }
  empty?: ReactNode
}

export function GameRail({ heading, games, noteOf, more, empty }: GameRailProps) {
  const t = useTranslations('game.rail')
  const { rail, list, canPrev, canNext, follow, prev, next } = useRailPage()
  return (
    <Stack as="section" gap="md" aria-label={heading}>
      <SectionHeader
        heading={heading}
        controls={
          (canPrev || canNext) && (
            <Inline gap="xs" align="center" wrap={false} className="max-sm:hidden">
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
        more={more}
      />
      {games.length === 0 ? (
        empty
      ) : (
        <ScrollArea ref={rail} direction="horizontal" className="-m-2" onScrollCapture={follow}>
          <Grid
            ref={list}
            as="ul"
            aria-label={heading}
            className="w-max grid-flow-col grid-cols-none p-2"
            style={{ gridAutoColumns: `min(${gameCardMin}, 85vw)` }}
          >
            {games.map(game => (
              <Stack as="li" key={game.id}>
                <GameCard game={game} note={noteOf?.(game)} />
              </Stack>
            ))}
          </Grid>
        </ScrollArea>
      )}
    </Stack>
  )
}
