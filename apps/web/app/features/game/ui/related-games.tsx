import { Text } from '@hina-ui/react'
import { useLocale, useMessages, useTranslations } from 'use-intl'
import { labelOf } from '~/shared/i18n/labels'
import { otherWorks, type DeveloperWorks, type GameRelation } from '../game-related'
import { GameRail } from './game-rail'

type RelatedGamesProps = {
  gameId: number
  relations: readonly GameRelation[]
  works: DeveloperWorks | undefined
}

export function RelatedGames({ gameId, relations, works }: RelatedGamesProps) {
  const t = useTranslations('game.related')
  const labels = useMessages().game.relation
  const locale = useLocale()
  const others = otherWorks(works?.games ?? [], gameId, relations)
  return (
    <>
      {relations.length > 0 && (
        <GameRail
          heading={t('relations')}
          games={relations.map(relation => relation.to_game)}
          noteOf={game => (
            <Text size="sm" tone="muted">
              {labelOf(
                labels,
                relations.find(relation => relation.to_game.id === game.id)?.relation ?? '',
              )}
            </Text>
          )}
        />
      )}
      {works !== undefined && others.length > 0 && (
        <GameRail
          heading={t('works', { developer: works.developer.name })}
          games={others}
          more={{ label: t('allWorks'), to: `/${locale}/developer/${works.developer.id}` }}
        />
      )}
    </>
  )
}
